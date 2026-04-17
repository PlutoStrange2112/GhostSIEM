package syslog

import (
	"bufio"
	"context"
	"net"
	"time"

	"github.com/google/uuid"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type Collector struct {
	socketPath string
	tenantID   uuid.UUID
	agentID    uuid.UUID
	out        chan<- models.Event
}

func New(socketPath string, tenantID, agentID uuid.UUID, out chan<- models.Event) *Collector {
	return &Collector{
		socketPath: socketPath,
		tenantID:   tenantID,
		agentID:    agentID,
		out:        out,
	}
}

// Run listens on the Unix syslog socket and emits events until ctx is cancelled.
func (c *Collector) Run(ctx context.Context) error {
	conn, err := net.Listen("unixgram", c.socketPath)
	if err != nil {
		// Fall back to UDP syslog
		conn, err = net.Listen("udp", "127.0.0.1:514")
		if err != nil {
			return err
		}
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	for {
		nc, err := conn.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				continue
			}
		}
		go c.handleConn(ctx, nc)
	}
}

func (c *Collector) handleConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
		}
		line := scanner.Text()
		if line == "" {
			continue
		}
		c.out <- models.Event{
			ID:        uuid.New(),
			TenantID:  c.tenantID,
			AgentID:   c.agentID,
			Source:    models.SourceSyslog,
			Category:  models.CategorySystem,
			Severity:  models.SeverityInfo,
			Timestamp: time.Now(),
			Raw:       line,
		}
	}
}
