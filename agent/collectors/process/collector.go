package process

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type Collector struct {
	tenantID uuid.UUID
	agentID  uuid.UUID
	out      chan<- models.Event
	interval time.Duration
}

func New(tenantID, agentID uuid.UUID, out chan<- models.Event) *Collector {
	return &Collector{
		tenantID: tenantID,
		agentID:  agentID,
		out:      out,
		interval: 30 * time.Second,
	}
}

// Run periodically snapshots running processes and emits new/changed entries.
func (c *Collector) Run(ctx context.Context) error {
	seen := make(map[string]struct{})
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			procs, err := listProcesses()
			if err != nil {
				continue
			}
			for _, p := range procs {
				if _, ok := seen[p]; !ok {
					seen[p] = struct{}{}
					c.out <- models.Event{
						ID:        uuid.New(),
						TenantID:  c.tenantID,
						AgentID:   c.agentID,
						Source:    models.SourceProcess,
						Category:  models.CategoryProcess,
						Severity:  models.SeverityInfo,
						Timestamp: time.Now(),
						Raw:       "new_process: " + p,
						Parsed:    map[string]interface{}{"process": p},
					}
				}
			}
			// Clean up processes that are no longer running
			alive := make(map[string]struct{})
			for _, p := range procs {
				alive[p] = struct{}{}
			}
			for k := range seen {
				if _, ok := alive[k]; !ok {
					delete(seen, k)
				}
			}
		}
	}
}

func listProcesses() ([]string, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var procs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// Only numeric directories are PIDs
		pid := e.Name()
		allDigits := true
		for _, c := range pid {
			if c < '0' || c > '9' {
				allDigits = false
				break
			}
		}
		if !allDigits {
			continue
		}
		cmdline, err := os.ReadFile(filepath.Join("/proc", pid, "cmdline"))
		if err != nil {
			continue
		}
		cmd := strings.ReplaceAll(string(cmdline), "\x00", " ")
		procs = append(procs, fmt.Sprintf("pid=%s cmd=%s", pid, strings.TrimSpace(cmd)))
	}
	return procs, nil
}
