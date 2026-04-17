package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	agentcfg "github.com/ghosttechconsulting/gosiem/agent/config"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/auditd"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/fileintegrity"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/network"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/process"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/syslog"
	"github.com/ghosttechconsulting/gosiem/agent/transport"
	"github.com/ghosttechconsulting/gosiem/internal/models"
	"github.com/ghosttechconsulting/gosiem/pkg/logger"
	"github.com/ghosttechconsulting/gosiem/pkg/version"

	"github.com/google/uuid"
)

func main() {
	cfg, err := agentcfg.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	if err := logger.Init("production"); err != nil {
		os.Exit(1)
	}
	defer logger.Sync()
	log := logger.Get()

	log.Info("gosiem agent starting",
		zap.String("version", version.Version),
		zap.String("server", cfg.ServerURL),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := transport.NewClient(cfg.ServerURL, cfg.AgentToken, cfg.TLSCAFile, cfg.TLSCertFile, cfg.TLSKeyFile)
	if err != nil {
		log.Fatal("creating transport client", zap.Error(err))
	}

	tenantID := uuid.MustParse(getEnvOrDefault("GOSIEM_TENANT_ID", "00000000-0000-0000-0000-000000000000"))
	agentID := uuid.MustParse(getEnvOrDefault("GOSIEM_AGENT_ID", "00000000-0000-0000-0000-000000000001"))

	eventCh := make(chan models.Event, 10000)

	startCollector := func(name string, run func(context.Context) error) {
		go func() {
			if err := run(ctx); err != nil && err != context.Canceled {
				log.Error("collector stopped", zap.String("collector", name), zap.Error(err))
			}
		}()
		log.Info("collector started", zap.String("collector", name))
	}

	if cfg.Collectors.ProcessEnabled {
		startCollector("process", process.New(tenantID, agentID, eventCh).Run)
	}
	if cfg.Collectors.SyslogEnabled {
		startCollector("syslog", syslog.New(cfg.Collectors.SyslogSocket, tenantID, agentID, eventCh).Run)
	}
	if cfg.Collectors.NetworkEnabled {
		startCollector("network", network.New(tenantID, agentID, eventCh).Run)
	}
	if cfg.Collectors.AuditdEnabled {
		startCollector("auditd", auditd.New(tenantID, agentID, eventCh).Run)
	}
	if cfg.Collectors.FileIntegrity.Enabled {
		startCollector("fileintegrity", fileintegrity.New(tenantID, agentID, cfg.Collectors.FileIntegrity.Paths, eventCh).Run)
	}

	// Platform-specific collectors (e.g. Windows Event Log)
	startPlatformCollectors(ctx, cfg, tenantID, agentID, eventCh, log)

	go runFlusher(ctx, cfg, client, eventCh, log)
	go runHeartbeat(ctx, cfg, client, agentID, log)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("agent shutting down")
	cancel()
	time.Sleep(2 * time.Second)
}

func runFlusher(ctx context.Context, cfg *agentcfg.Config, client *transport.Client, ch <-chan models.Event, log *zap.Logger) {
	ticker := time.NewTicker(cfg.FlushInterval)
	defer ticker.Stop()

	batch := make([]models.Event, 0, cfg.BatchSize)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		sendCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if err := client.SendEvents(sendCtx, batch); err != nil {
			log.Warn("sending events", zap.Error(err), zap.Int("count", len(batch)))
		} else {
			log.Debug("flushed events", zap.Int("count", len(batch)))
		}
		batch = batch[:0]
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case e := <-ch:
			batch = append(batch, e)
			if len(batch) >= cfg.BatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func runHeartbeat(ctx context.Context, cfg *agentcfg.Config, client *transport.Client, agentID uuid.UUID, log *zap.Logger) {
	ticker := time.NewTicker(cfg.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hb := models.AgentHeartbeat{
				AgentID:   agentID,
				Timestamp: time.Now(),
			}
			hbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			if err := client.SendHeartbeat(hbCtx, hb); err != nil {
				log.Warn("heartbeat failed", zap.Error(err))
			}
			cancel()
		}
	}
}

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
