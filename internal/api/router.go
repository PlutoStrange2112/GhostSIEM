package api

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/handlers"
	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/auth"
	"github.com/ghosttechconsulting/gosiem/internal/config"
)

type Services struct {
	Auth      *handlers.AuthHandler
	Agents    *handlers.AgentsHandler
	Events    *handlers.EventsHandler
	Alerts    *handlers.AlertsHandler
	Playbooks *handlers.PlaybooksHandler
	Rules     *handlers.RulesHandler
	Users     *handlers.UsersHandler
	Audit     *handlers.AuditHandler
	Health    *handlers.HealthHandler
}

func NewRouter(cfg *config.Config, svc *Services, jwtSvc *auth.JWTService, log *zap.Logger, staticFS fs.FS) http.Handler {
	r := chi.NewRouter()

	// Global middleware stack (outermost = first executed)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestLogger(log))
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.RateLimitByIP(300))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins(cfg.Env),
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-CSRF-Token", "X-Request-Id"},
		ExposedHeaders:   []string{"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Public routes
	r.Get("/health", svc.Health.Liveness)
	r.Get("/ready", svc.Health.Readiness)

	// Auth routes (rate-limited more aggressively)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Use(middleware.RateLimitLogin())
		r.Post("/login", svc.Auth.Login)
		r.Post("/register", svc.Auth.Register)
		r.Post("/refresh", svc.Auth.Refresh)
		r.With(middleware.Authenticate(jwtSvc)).Post("/logout", svc.Auth.Logout)
		r.With(middleware.Authenticate(jwtSvc)).Get("/me", svc.Auth.Me)
	})

	// Protected API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Authenticate(jwtSvc))
		r.Use(middleware.CSRF)

		// Agents
		r.Route("/agents", func(r chi.Router) {
			r.Get("/", svc.Agents.List)
			r.Get("/{agentID}", svc.Agents.Get)
			r.Delete("/{agentID}", svc.Agents.Delete)
			r.Post("/{agentID}/revoke", svc.Agents.RevokeToken)
		})

		// Events
		r.Route("/events", func(r chi.Router) {
			r.Get("/", svc.Events.List)
			r.Get("/{eventID}", svc.Events.Get)
		})

		// Alerts
		r.Route("/alerts", func(r chi.Router) {
			r.Get("/", svc.Alerts.List)
			r.Get("/{alertID}", svc.Alerts.Get)
			r.Patch("/{alertID}/status", svc.Alerts.UpdateStatus)
			r.Post("/{alertID}/assign", svc.Alerts.Assign)
		})

		// Playbooks (admin/owner only for write operations)
		r.Route("/playbooks", func(r chi.Router) {
			r.Get("/", svc.Playbooks.List)
			r.Get("/{playbookID}", svc.Playbooks.Get)
			r.With(middleware.RequireRole("owner", "admin")).Post("/", svc.Playbooks.Create)
			r.With(middleware.RequireRole("owner", "admin")).Put("/{playbookID}", svc.Playbooks.Update)
			r.With(middleware.RequireRole("owner", "admin")).Delete("/{playbookID}", svc.Playbooks.Delete)
			r.Post("/{playbookID}/run", svc.Playbooks.Run)
			r.Get("/{playbookID}/runs", svc.Playbooks.ListRuns)
		})

		// Correlation rules (admin/owner only for writes)
		r.Route("/rules", func(r chi.Router) {
			r.Get("/", svc.Rules.List)
			r.Get("/{ruleID}", svc.Rules.Get)
			r.With(middleware.RequireRole("owner", "admin")).Post("/", svc.Rules.Create)
			r.With(middleware.RequireRole("owner", "admin")).Put("/{ruleID}", svc.Rules.Update)
			r.With(middleware.RequireRole("owner", "admin")).Post("/{ruleID}/toggle", svc.Rules.Toggle)
			r.With(middleware.RequireRole("owner", "admin")).Delete("/{ruleID}", svc.Rules.Delete)
		})

		// User management (admin/owner only for writes)
		r.Route("/users", func(r chi.Router) {
			r.Get("/", svc.Users.List)
			r.With(middleware.RequireRole("owner", "admin")).Patch("/{userID}/role", svc.Users.UpdateRole)
			r.With(middleware.RequireRole("owner", "admin")).Delete("/{userID}", svc.Users.Deactivate)
		})

		// Audit log (owner/admin read-only)
		r.With(middleware.RequireRole("owner", "admin")).Get("/audit", svc.Audit.List)
	})

	// Agent ingest endpoint (authenticated by agent token, not user JWT)
	r.Route("/ingest/v1", func(r chi.Router) {
		r.Post("/register", svc.Agents.Register)
		r.Post("/events", svc.Agents.IngestEvents)
		r.Post("/heartbeat", svc.Agents.Heartbeat)
	})

	// Serve embedded SPA for all non-API routes (production only — dev uses Vite)
	if _, err := staticFS.Open("dist/index.html"); err == nil {
		stripped, _ := fs.Sub(staticFS, "dist")
		r.Handle("/*", spaHandler(stripped))
	}

	return r
}

// spaHandler serves static assets directly and falls back to index.html for SPA routes.
func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fsys.Open(path); err != nil {
			// Not a real file — serve index.html for client-side routing
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func allowedOrigins(env string) []string {
	if env == "production" {
		return []string{"https://app.ghosttechconsulting.com"}
	}
	return []string{"http://localhost:3000", "https://localhost:3000"}
}
