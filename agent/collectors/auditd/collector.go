package auditd

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// Collector tails auditd events from the audit socket (/var/run/audispd_events)
// or falls back to reading from a Unix domain socket. This collector handles
// Linux Audit Framework messages (syscall, execve, path records, etc.).
type Collector struct {
	tenantID   uuid.UUID
	agentID    uuid.UUID
	socketPath string
	out        chan<- models.Event
}

func New(tenantID, agentID uuid.UUID, out chan<- models.Event) *Collector {
	return &Collector{
		tenantID:   tenantID,
		agentID:    agentID,
		socketPath: "/var/run/audispd_events",
		out:        out,
	}
}

// Run connects to the auditd socket and streams audit records.
func (c *Collector) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := c.connect(ctx); err != nil {
			// Reconnect backoff
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Second):
			}
		}
	}
}

func (c *Collector) connect(ctx context.Context) error {
	conn, err := net.Dial("unix", c.socketPath)
	if err != nil {
		return fmt.Errorf("connecting to auditd socket: %w", err)
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		event := c.parseLine(line)
		select {
		case c.out <- event:
		case <-ctx.Done():
			return nil
		}
	}
	return scanner.Err()
}

func (c *Collector) parseLine(line string) models.Event {
	severity := models.SeverityInfo
	category := models.CategorySystem
	tags := []string{"auditd"}

	parsed := parseAuditRecord(line)
	msgType := parsed["type"]

	// Escalate severity based on audit record type
	switch msgType {
	case "SYSCALL":
		category = models.CategoryProcess
		if syscall, ok := parsed["syscall"]; ok {
			// Flag privilege-related syscalls
			switch syscall {
			case "59", "322": // execve, execveat
				tags = append(tags, "exec")
			case "105", "106", "117": // setuid, setgid, setresuid
				severity = models.SeverityHigh
				tags = append(tags, "privilege_change")
				category = models.CategoryAuthentication
			}
		}
	case "USER_AUTH", "USER_LOGIN", "USER_LOGOUT":
		category = models.CategoryAuthentication
		if result, ok := parsed["res"]; ok && result == "failed" {
			severity = models.SeverityMedium
			tags = append(tags, "auth_failure")
		}
	case "USER_CMD", "CRED_REFR":
		category = models.CategoryAuthentication
	case "NETFILTER_PKT":
		category = models.CategoryNetwork
	case "AVC":
		severity = models.SeverityMedium
		tags = append(tags, "selinux_denial")
	case "ANOM_PROMISCUOUS", "ANOM_ABEND", "ANOM_EXEC":
		severity = models.SeverityHigh
		tags = append(tags, "anomaly")
	}

	return models.Event{
		ID:        uuid.New(),
		TenantID:  c.tenantID,
		AgentID:   c.agentID,
		Source:    models.SourceAuditd,
		Category:  category,
		Severity:  severity,
		Timestamp: time.Now(),
		Raw:       line,
		Parsed:    toInterfaceMap(parsed),
		Tags:      tags,
	}
}

// parseAuditRecord parses "type=X msg=audit(...): key=val key2=val2" lines.
func parseAuditRecord(line string) map[string]string {
	result := make(map[string]string)

	// Extract type
	if idx := strings.Index(line, "type="); idx >= 0 {
		rest := line[idx+5:]
		if end := strings.IndexByte(rest, ' '); end > 0 {
			result["type"] = rest[:end]
		}
	}

	// Parse key=value pairs after the msg= timestamp
	if idx := strings.Index(line, "): "); idx >= 0 {
		pairs := strings.Fields(line[idx+3:])
		for _, pair := range pairs {
			kv := strings.SplitN(pair, "=", 2)
			if len(kv) == 2 {
				result[kv[0]] = strings.Trim(kv[1], `"`)
			}
		}
	}
	return result
}

func toInterfaceMap(m map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
