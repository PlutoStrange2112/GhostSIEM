package fileintegrity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// Collector performs File Integrity Monitoring (FIM) by periodically hashing
// files under configured paths and emitting events on any change.
type Collector struct {
	tenantID uuid.UUID
	agentID  uuid.UUID
	paths    []string
	out      chan<- models.Event
	interval time.Duration
	baseline map[string]fileRecord
}

type fileRecord struct {
	Hash    string
	Size    int64
	ModTime time.Time
}

func New(tenantID, agentID uuid.UUID, paths []string, out chan<- models.Event) *Collector {
	if len(paths) == 0 {
		paths = []string{"/etc", "/usr/bin", "/usr/sbin", "/bin", "/sbin"}
	}
	return &Collector{
		tenantID: tenantID,
		agentID:  agentID,
		paths:    paths,
		out:      out,
		interval: 5 * time.Minute,
		baseline: make(map[string]fileRecord),
	}
}

// Run builds an initial baseline then periodically checks for drift.
func (c *Collector) Run(ctx context.Context) error {
	// Build initial baseline silently
	c.scan(ctx, true)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			c.scan(ctx, false)
		}
	}
}

func (c *Collector) scan(ctx context.Context, baseline bool) {
	current := make(map[string]fileRecord)

	for _, root := range c.paths {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			info, err := d.Info()
			if err != nil {
				return nil
			}

			hash, err := hashFile(path)
			if err != nil {
				return nil
			}

			current[path] = fileRecord{Hash: hash, Size: info.Size(), ModTime: info.ModTime()}
			return nil
		})
	}

	if baseline {
		c.baseline = current
		return
	}

	// Detect modifications and new files
	for path, rec := range current {
		if prev, ok := c.baseline[path]; !ok {
			c.emit("file_created", path, rec, "", models.SeverityMedium)
		} else if prev.Hash != rec.Hash {
			c.emit("file_modified", path, rec, prev.Hash, models.SeverityHigh)
		}
	}

	// Detect deleted files
	for path, prev := range c.baseline {
		if _, ok := current[path]; !ok {
			c.emit("file_deleted", path, prev, "", models.SeverityHigh)
		}
	}

	c.baseline = current
}

func (c *Collector) emit(eventType, path string, rec fileRecord, prevHash string, severity models.Severity) {
	parsed := map[string]interface{}{
		"event_type": eventType,
		"path":       path,
		"hash":       rec.Hash,
		"size":       rec.Size,
		"mod_time":   rec.ModTime.Format(time.RFC3339),
	}
	if prevHash != "" {
		parsed["previous_hash"] = prevHash
	}

	raw := fmt.Sprintf("%s path=%s hash=%s", eventType, path, rec.Hash)

	c.out <- models.Event{
		ID:        uuid.New(),
		TenantID:  c.tenantID,
		AgentID:   c.agentID,
		Source:    models.SourceFile,
		Category:  models.CategoryFile,
		Severity:  severity,
		Timestamp: time.Now(),
		Raw:       raw,
		Parsed:    parsed,
		Tags:      []string{"fim", eventType},
	}
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
