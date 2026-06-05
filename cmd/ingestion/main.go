package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/event-monitoring/internal/config"
	"github.com/event-monitoring/internal/database"
	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/kafka"
	"github.com/event-monitoring/internal/models"
	"github.com/event-monitoring/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Println("warning: JWT_SECRET not set")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	events := repository.NewEventRepository(pool)
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer producer.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Post("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		var incoming models.IncomingEvent
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := validateEvent(incoming); err != nil {
			httputil.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if incoming.Payload == nil {
			incoming.Payload = json.RawMessage(`{}`)
		}

		id, err := events.Create(r.Context(), incoming)
		if err != nil {
			log.Printf("create event: %v", err)
			httputil.Error(w, http.StatusInternalServerError, "failed to save event")
			return
		}

		msg := models.KafkaEventMessage{
			EventID:    id,
			Source:     incoming.Source,
			EventType:  incoming.EventType,
			Severity:   incoming.Severity,
			OccurredAt: incoming.OccurredAt,
			Payload:    incoming.Payload,
		}
		if err := producer.PublishEvent(r.Context(), msg); err != nil {
			log.Printf("kafka publish: %v", err)
			httputil.Error(w, http.StatusInternalServerError, "failed to publish event")
			return
		}

		httputil.JSON(w, http.StatusCreated, map[string]interface{}{
			"id":     id,
			"status": models.EventStatusNew,
		})
	})

	addr := ":" + cfg.IngestionPort
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("event-ingestion listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	waitShutdown(srv)
}

func validateEvent(e models.IncomingEvent) error {
	if e.Source == "" {
		return errField("source is required")
	}
	if e.EventType == "" {
		return errField("event_type is required")
	}
	if e.Severity == "" {
		return errField("severity is required")
	}
	if e.OccurredAt.IsZero() {
		return errField("occurred_at is required")
	}
	return nil
}

type fieldError string

func (e fieldError) Error() string { return string(e) }
func errField(msg string) error    { return fieldError(msg) }

func waitShutdown(srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
