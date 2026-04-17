package network

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// Collector reads /proc/net/tcp and /proc/net/tcp6 on Linux to track
// active connections, emitting events when new connections appear or
// existing ones disappear.
type Collector struct {
	tenantID uuid.UUID
	agentID  uuid.UUID
	out      chan<- models.Event
	interval time.Duration
	// Map of "localIP:port->remoteIP:port" to connection state
	seen map[string]connEntry
}

type connEntry struct {
	local  string
	remote string
	state  string
	proto  string
}

func New(tenantID, agentID uuid.UUID, out chan<- models.Event) *Collector {
	return &Collector{
		tenantID: tenantID,
		agentID:  agentID,
		out:      out,
		interval: 15 * time.Second,
		seen:     make(map[string]connEntry),
	}
}

// Run polls the kernel's TCP tables for connection changes.
func (c *Collector) Run(ctx context.Context) error {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// Initial snapshot — don't emit events for pre-existing connections
	initial, _ := c.snapshot()
	for k, v := range initial {
		c.seen[k] = v
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			current, err := c.snapshot()
			if err != nil {
				continue
			}

			// New connections
			for k, conn := range current {
				if _, ok := c.seen[k]; !ok {
					c.emit("new_connection", conn, models.SeverityInfo)
					// Flag uncommon destination ports as medium severity
					if isUncommonPort(conn.remote) {
						c.emit("uncommon_port", conn, models.SeverityMedium)
					}
				}
			}

			// Closed connections (only emit for established ones to avoid noise)
			for k, conn := range c.seen {
				if _, ok := current[k]; !ok && conn.state == "ESTABLISHED" {
					c.emit("connection_closed", conn, models.SeverityInfo)
				}
			}

			c.seen = current
		}
	}
}

func (c *Collector) emit(eventType string, conn connEntry, severity models.Severity) {
	c.out <- models.Event{
		ID:       uuid.New(),
		TenantID: c.tenantID,
		AgentID:  c.agentID,
		Source:   models.SourceNetwork,
		Category: models.CategoryNetwork,
		Severity: severity,
		Timestamp: time.Now(),
		Raw: fmt.Sprintf("%s proto=%s local=%s remote=%s state=%s",
			eventType, conn.proto, conn.local, conn.remote, conn.state),
		Parsed: map[string]interface{}{
			"event_type": eventType,
			"proto":      conn.proto,
			"local":      conn.local,
			"remote":     conn.remote,
			"state":      conn.state,
		},
		Tags: []string{"network", eventType},
	}
}

func (c *Collector) snapshot() (map[string]connEntry, error) {
	result := make(map[string]connEntry)

	for _, file := range []struct{ path, proto string }{
		{"/proc/net/tcp", "tcp4"},
		{"/proc/net/tcp6", "tcp6"},
		{"/proc/net/udp", "udp4"},
		{"/proc/net/udp6", "udp6"},
	} {
		entries, err := parseProcNet(file.path, file.proto)
		if err != nil {
			continue
		}
		for k, v := range entries {
			result[k] = v
		}
	}
	return result, nil
}

func parseProcNet(path, proto string) (map[string]connEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	result := make(map[string]connEntry)
	scanner := bufio.NewScanner(f)
	scanner.Scan() // skip header

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}

		local := hexToAddr(fields[1])
		remote := hexToAddr(fields[2])
		stateHex, _ := strconv.ParseUint(fields[3], 16, 8)
		state := tcpState(uint8(stateHex))

		key := local + "->" + remote
		result[key] = connEntry{
			local:  local,
			remote: remote,
			state:  state,
			proto:  proto,
		}
	}
	return result, nil
}

// hexToAddr converts a /proc/net/tcp hex address (little-endian) to IP:port.
func hexToAddr(hex32 string) string {
	parts := strings.Split(hex32, ":")
	if len(parts) != 2 {
		return hex32
	}
	addrHex, portHex := parts[0], parts[1]

	portNum, _ := strconv.ParseUint(portHex, 16, 16)

	// IPv4: 8-char hex little-endian
	if len(addrHex) == 8 {
		b, err := hex.DecodeString(addrHex)
		if err != nil || len(b) < 4 {
			return hex32
		}
		ip := net.IPv4(b[3], b[2], b[1], b[0])
		return fmt.Sprintf("%s:%d", ip.String(), portNum)
	}

	// IPv6: 32-char hex
	if len(addrHex) == 32 {
		b, err := hex.DecodeString(addrHex)
		if err != nil || len(b) < 16 {
			return hex32
		}
		// Reverse byte order in each 4-byte group
		for i := 0; i < 16; i += 4 {
			b[i], b[i+3] = b[i+3], b[i]
			b[i+1], b[i+2] = b[i+2], b[i+1]
		}
		ip := net.IP(b)
		return fmt.Sprintf("[%s]:%d", ip.String(), portNum)
	}

	return hex32
}

func tcpState(s uint8) string {
	states := map[uint8]string{
		0x01: "ESTABLISHED", 0x02: "SYN_SENT", 0x03: "SYN_RECV",
		0x04: "FIN_WAIT1", 0x05: "FIN_WAIT2", 0x06: "TIME_WAIT",
		0x07: "CLOSE", 0x08: "CLOSE_WAIT", 0x09: "LAST_ACK",
		0x0A: "LISTEN", 0x0B: "CLOSING",
	}
	if name, ok := states[s]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(0x%02x)", s)
}

// isUncommonPort flags destination ports that are typically unexpected.
func isUncommonPort(addr string) bool {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return false
	}
	portStr := parts[len(parts)-1]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return false
	}
	// Common ports that should NOT trigger alerts
	common := map[int]bool{
		80: true, 443: true, 53: true, 22: true, 25: true, 587: true,
		465: true, 993: true, 143: true, 110: true, 995: true,
		8080: true, 8443: true, 3306: true, 5432: true, 6379: true,
	}
	return !common[port] && port < 1024
}
