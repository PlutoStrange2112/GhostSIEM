//go:build windows

package windowsevent

import (
	"context"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/google/uuid"
	"golang.org/x/sys/windows"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// Windows Event Log channels to monitor
var defaultChannels = []string{
	"Security",
	"System",
	"Application",
	"Microsoft-Windows-Sysmon/Operational",
	"Microsoft-Windows-PowerShell/Operational",
	"Microsoft-Windows-TaskScheduler/Operational",
}

// evtSubscribe / evtNext / evtRenderEventXml are loaded from wevtapi.dll
var (
	wevtapi            = windows.NewLazySystemDLL("wevtapi.dll")
	procEvtSubscribe   = wevtapi.NewProc("EvtSubscribe")
	procEvtNext        = wevtapi.NewProc("EvtNext")
	procEvtRender      = wevtapi.NewProc("EvtRender")
	procEvtClose       = wevtapi.NewProc("EvtClose")
)

const (
	evtSubscribeStartAtOldestRecord = 2
	evtSubscribeToFutureEvents      = 1
	evtRenderEventXml               = 1
)

// Collector subscribes to Windows Event Log channels and emits security-relevant events.
type Collector struct {
	tenantID uuid.UUID
	agentID  uuid.UUID
	channels []string
	out      chan<- models.Event
}

func New(tenantID, agentID uuid.UUID, out chan<- models.Event) *Collector {
	return &Collector{
		tenantID: tenantID,
		agentID:  agentID,
		channels: defaultChannels,
		out:      out,
	}
}

func (c *Collector) Run(ctx context.Context) error {
	handles := make([]uintptr, 0, len(c.channels))
	defer func() {
		for _, h := range handles {
			if h != 0 {
				procEvtClose.Call(h)
			}
		}
	}()

	for _, ch := range c.channels {
		h, err := c.subscribe(ch)
		if err != nil {
			// Channel may not exist on all Windows versions — skip silently
			continue
		}
		handles = append(handles, h)
		go c.poll(ctx, h, ch)
	}

	<-ctx.Done()
	return ctx.Err()
}

func (c *Collector) subscribe(channel string) (uintptr, error) {
	chPtr, err := syscall.UTF16PtrFromString(channel)
	if err != nil {
		return 0, err
	}
	h, _, lastErr := procEvtSubscribe.Call(
		0, 0,
		uintptr(unsafe.Pointer(chPtr)),
		0, 0, 0, 0,
		uintptr(evtSubscribeToFutureEvents),
	)
	if h == 0 {
		return 0, fmt.Errorf("EvtSubscribe failed for %s: %w", channel, lastErr)
	}
	return h, nil
}

func (c *Collector) poll(ctx context.Context, subscriptionHandle uintptr, channel string) {
	buf := make([]uintptr, 16)
	xmlBuf := make([]uint16, 65536)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		var returned uint32
		ret, _, _ := procEvtNext.Call(
			subscriptionHandle,
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&buf[0])),
			500, // 500ms timeout
			0,
			uintptr(unsafe.Pointer(&returned)),
		)
		if ret == 0 {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		for i := uint32(0); i < returned; i++ {
			evtHandle := buf[i]
			xml := c.renderXML(evtHandle, xmlBuf)
			procEvtClose.Call(evtHandle)
			if xml == "" {
				continue
			}

			severity, category := classifyEvent(channel, xml)
			c.out <- models.Event{
				ID:        uuid.New(),
				TenantID:  c.tenantID,
				AgentID:   c.agentID,
				Source:    models.SourceWindowsEvent,
				Category:  category,
				Severity:  severity,
				Timestamp: time.Now(),
				Raw:       xml,
				Parsed:    map[string]interface{}{"channel": channel},
				Tags:      []string{"windows", "event_log", channel},
			}
		}
	}
}

func (c *Collector) renderXML(evtHandle uintptr, buf []uint16) string {
	var used, propCount uint32
	procEvtRender.Call(
		0, evtHandle,
		uintptr(evtRenderEventXml),
		uintptr(len(buf)*2),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&used)),
		uintptr(unsafe.Pointer(&propCount)),
	)
	if used == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:used/2])
}

// classifyEvent maps channel + event content to a severity/category.
func classifyEvent(channel, xml string) (models.Severity, models.EventCategory) {
	switch channel {
	case "Security":
		return classifySecurityEvent(xml)
	case "Microsoft-Windows-Sysmon/Operational":
		return classifySysmonEvent(xml)
	case "Microsoft-Windows-PowerShell/Operational":
		return models.SeverityMedium, models.CategoryProcess
	default:
		return models.SeverityInfo, models.CategorySystem
	}
}

func classifySecurityEvent(xml string) (models.Severity, models.EventCategory) {
	// Parse EventID from XML — production would use encoding/xml
	contains := func(s string) bool {
		return len(xml) > 0 && containsStr(xml, s)
	}

	switch {
	case contains("<EventID>4625</EventID>"):
		return models.SeverityMedium, models.CategoryAuthentication // Failed logon
	case contains("<EventID>4648</EventID>"):
		return models.SeverityMedium, models.CategoryAuthentication // Explicit credential logon
	case contains("<EventID>4720</EventID>"), contains("<EventID>4732</EventID>"):
		return models.SeverityHigh, models.CategoryAuthentication // Account created / added to group
	case contains("<EventID>4728</EventID>"), contains("<EventID>4756</EventID>"):
		return models.SeverityHigh, models.CategoryAuthentication // Added to privileged group
	case contains("<EventID>1102</EventID>"), contains("<EventID>1100</EventID>"):
		return models.SeverityCritical, models.CategorySystem // Audit log cleared
	case contains("<EventID>4688</EventID>"):
		return models.SeverityInfo, models.CategoryProcess // Process created
	case contains("<EventID>4624</EventID>"):
		return models.SeverityInfo, models.CategoryAuthentication // Successful logon
	default:
		return models.SeverityInfo, models.CategorySystem
	}
}

func classifySysmonEvent(xml string) (models.Severity, models.EventCategory) {
	contains := func(s string) bool { return containsStr(xml, s) }

	switch {
	case contains("<EventID>1</EventID>"):
		return models.SeverityInfo, models.CategoryProcess // Process Create
	case contains("<EventID>3</EventID>"):
		return models.SeverityInfo, models.CategoryNetwork // Network Connect
	case contains("<EventID>7</EventID>"):
		return models.SeverityMedium, models.CategoryProcess // Image Load
	case contains("<EventID>8</EventID>"):
		return models.SeverityHigh, models.CategoryProcess // CreateRemoteThread
	case contains("<EventID>11</EventID>"):
		return models.SeverityInfo, models.CategoryFile // File Create
	case contains("<EventID>13</EventID>"):
		return models.SeverityMedium, models.CategorySystem // Registry Set
	case contains("<EventID>22</EventID>"):
		return models.SeverityInfo, models.CategoryNetwork // DNS Query
	default:
		return models.SeverityInfo, models.CategorySystem
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}
