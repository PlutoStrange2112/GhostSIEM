//go:build windows

package main

import (
	"context"

	"go.uber.org/zap"

	agentcfg "github.com/ghosttechconsulting/gosiem/agent/config"
	"github.com/ghosttechconsulting/gosiem/agent/collectors/windowsevent"
	"github.com/ghosttechconsulting/gosiem/internal/models"

	"github.com/google/uuid"
)

func startPlatformCollectors(ctx context.Context, cfg *agentcfg.Config, tenantID, agentID uuid.UUID, eventCh chan<- models.Event, log *zap.Logger) {
	if cfg.Collectors.WindowsEventEnabled {
		wc := windowsevent.New(tenantID, agentID, eventCh)
		go func() {
			if err := wc.Run(ctx); err != nil && err != context.Canceled {
				log.Error("collector stopped", zap.String("collector", "winevent"), zap.Error(err))
			}
		}()
		log.Info("collector started", zap.String("collector", "winevent"))
	}
}
