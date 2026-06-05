package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/event-monitoring/internal/api/handlers"
	"github.com/event-monitoring/internal/auth"
	"github.com/event-monitoring/internal/config"
	"github.com/event-monitoring/internal/database"
	"github.com/event-monitoring/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	auth.EnsureSeedPasswords(ctx, pool)

	jwtSvc, err := auth.NewJWTService(cfg.JWTSecret, cfg.JWTExpiry)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	users := repository.NewUserRepository(pool)
	events := repository.NewEventRepository(pool)
	incidents := repository.NewIncidentRepository(pool)
	rules := repository.NewRuleRepository(pool)
	audit := repository.NewAuditRepository(pool)
	dashboard := repository.NewDashboardRepository(pool)

	authH := handlers.NewAuthHandler(users, audit, jwtSvc)
	eventH := handlers.NewEventHandler(events)
	incidentH := handlers.NewIncidentHandler(incidents, audit)
	ruleH := handlers.NewRuleHandler(rules, audit)
	dashH := handlers.NewDashboardHandler(dashboard, audit)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/api/v1/auth/login", authH.Login)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(jwtSvc.Middleware)
		r.Get("/auth/me", authH.Me)

		r.Get("/dashboard", dashH.Summary)

		r.Get("/events", eventH.List)
		r.Get("/events/{id}", eventH.Get)

		r.Get("/incidents", incidentH.List)
		r.Get("/incidents/{id}", incidentH.Get)
		r.Get("/incidents/{id}/audit", incidentH.AuditHistory)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole("admin", "operator"))
			r.Patch("/incidents/{id}/status", incidentH.UpdateStatus)
		})

		r.Get("/rules", ruleH.List)
		r.Get("/rules/{id}", ruleH.Get)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole("admin"))
			r.Post("/rules", ruleH.Create)
			r.Put("/rules/{id}", ruleH.Update)
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole("admin", "analyst", "operator"))
			r.Get("/audit", dashH.AuditLog)
		})
	})

	addr := ":" + cfg.APIPort
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		log.Printf("api-service listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()
	waitShutdown(srv)
}

func waitShutdown(srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
