//go:build !windows

package main

import (
	"context"

	"go.uber.org/zap"

	agentcfg "github.com/ghosttechconsulting/gosiem/agent/config"
	"github.com/ghosttechconsulting/gosiem/internal/models"

	"github.com/google/uuid"
)

func startPlatformCollectors(_ context.Context, _ *agentcfg.Config, _, _ uuid.UUID, _ chan<- models.Event, _ *zap.Logger) {
}
