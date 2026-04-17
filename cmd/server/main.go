package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api"
	"github.com/ghosttechconsulting/gosiem/internal/api/handlers"
	"github.com/ghosttechconsulting/gosiem/internal/auth"
	"github.com/ghosttechconsulting/gosiem/internal/config"
	"github.com/ghosttechconsulting/gosiem/internal/db"
	"github.com/ghosttechconsulting/gosiem/internal/gcp"
	"github.com/ghosttechconsulting/gosiem/internal/siem/correlation"
	"github.com/ghosttechconsulting/gosiem/internal/siem/ingestion"
	"github.com/ghosttechconsulting/gosiem/internal/siem/storage"
	"github.com/ghosttechconsulting/gosiem/internal/soar/executor"
	"github.com/ghosttechconsulting/gosiem/internal/static"
	"github.com/ghosttechconsulting/gosiem/pkg/logger"
	"github.com/ghosttechconsulting/gosiem/pkg/version"
)

// gcpEnabled reports whether GCP services should be initialized.
func gcpEnabled(cfg *config.Config) bool {
	return cfg.GCP.ProjectID != ""
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	if err := logger.Init(cfg.Env); err != nil {
		fmt.Fprintf(os.Stderr, "logger init error: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()
	log := logger.Get()

	log.Info("starting gosiem server",
		zap.String("version", version.Version),
		zap.String("commit", version.Commit),
		zap.String("env", cfg.Env),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ─── Database ──────────────────────────────────────────────────────────────
	pool, err := db.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatal("connecting to database", zap.Error(err))
	}
	defer pool.Close()
	log.Info("database connected")

	// ─── Redis ─────────────────────────────────────────────────────────────────
	rdbOpts, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		log.Fatal("parsing redis url", zap.Error(err))
	}
	rdb := redis.NewClient(rdbOpts)
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("connecting to redis", zap.Error(err))
	}
	log.Info("redis connected")

	// ─── GCP Clients & SIEM Pipeline ───────────────────────────────────────────
	correlator := correlation.NewEngine(pool, log)
	var eventStore storage.EventStore
	if gcpEnabled(cfg) {
		bqStore, err := storage.NewBigQueryStore(ctx, cfg.GCP.ProjectID, cfg.GCP.BigQueryDataset, cfg.GCP.BigQueryTable)
		if err != nil {
			log.Fatal("connecting to bigquery", zap.Error(err))
		}
		defer bqStore.Close()
		eventStore = bqStore

		pubsubClient, err := gcp.NewPubSubClient(ctx, cfg.GCP.ProjectID, cfg.GCP.PubSubTopic)
		if err != nil {
			log.Fatal("connecting to pubsub", zap.Error(err))
		}
		defer pubsubClient.Close()

		sub, err := pubsubClient.NewSubscription(ctx, cfg.GCP.PubSubTopic+"-sub")
		if err != nil {
			log.Fatal("getting pubsub subscription", zap.Error(err))
		}
		pipeline := ingestion.NewPipeline(sub, eventStore, correlator, log)
		go func() {
			if err := pipeline.Run(ctx); err != nil {
				log.Error("ingestion pipeline stopped", zap.Error(err))
			}
		}()
	} else {
		log.Warn("GCP_PROJECT_ID not set — using PostgreSQL event store (dev mode)")
		eventStore = storage.NewPostgresEventStore(pool)
	}

	// ─── Auth Services ─────────────────────────────────────────────────────────
	jwtSvc := auth.NewJWTService(cfg.Auth)
	passwordSvc := auth.NewPasswordService(cfg.Auth)
	sessionSvc := auth.NewSessionService(rdb, jwtSvc, cfg.Auth)

	// ─── SOAR ──────────────────────────────────────────────────────────────────
	exec := executor.New(pool, log)

	// ─── Handlers ──────────────────────────────────────────────────────────────
	svc := &api.Services{
		Auth:      handlers.NewAuthHandler(pool, sessionSvc, passwordSvc, cfg.Auth, log),
		Agents:    handlers.NewAgentsHandler(pool, eventStore, correlator, log),
		Events:    handlers.NewEventsHandler(eventStore, log),
		Alerts:    handlers.NewAlertsHandler(pool, log),
		Playbooks: handlers.NewPlaybooksHandler(pool, exec, log),
		Rules:     handlers.NewRulesHandler(pool, log),
		Users:     handlers.NewUsersHandler(pool, log),
		Audit:     handlers.NewAuditHandler(pool, log),
		Health:    handlers.NewHealthHandler(pool, rdb),
	}

	router := api.NewRouter(cfg, svc, jwtSvc, log, static.FS)

	// ─── TLS ───────────────────────────────────────────────────────────────────
	tlsCfg := &tls.Config{
		MinVersion:               tls.VersionTLS13,
		PreferServerCipherSuites: true,
		CurvePreferences:         []tls.CurveID{tls.X25519, tls.CurveP256},
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		TLSConfig:    tlsCfg,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// ─── Graceful Shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("server listening", zap.String("addr", srv.Addr))
		var serveErr error
		if cfg.TLS.CertFile != "" && cfg.TLS.KeyFile != "" {
			serveErr = srv.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile)
		} else {
			log.Warn("TLS disabled — do not run without TLS in production")
			serveErr = srv.ListenAndServe()
		}
		if serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(serveErr))
		}
	}()

	<-quit
	log.Info("shutting down gracefully")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown error", zap.Error(err))
	}

	log.Info("server stopped")
}
