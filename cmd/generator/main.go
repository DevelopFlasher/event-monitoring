package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/event-monitoring/internal/config"
	"github.com/event-monitoring/internal/models"
)

var sources = []string{"payment-service", "auth-service", "inventory-service", "notification-service", "api-gateway"}
var eventTypes = []struct {
	Type     string
	Severity string
	Builder  func() map[string]interface{}
}{
	{
		Type: "timeout", Severity: "critical",
		Builder: func() map[string]interface{} {
			duration := rand.Intn(20000) + 1000
			return map[string]interface{}{
				"operation":    "create_payment",
				"request_id":   fmt.Sprintf("req-%d", rand.Int63()),
				"duration_ms":  duration,
				"threshold_ms": 3000,
				"message":      "payment provider response timeout",
			}
		},
	},
	{
		Type: "auth_failure", Severity: "high",
		Builder: func() map[string]interface{} {
			return map[string]interface{}{
				"user":          fmt.Sprintf("user%d@example.com", rand.Intn(100)),
				"attempt_count": rand.Intn(8) + 1,
				"ip":            fmt.Sprintf("10.0.%d.%d", rand.Intn(255), rand.Intn(255)),
			}
		},
	},
	{
		Type: "rate_limit", Severity: "medium",
		Builder: func() map[string]interface{} {
			return map[string]interface{}{
				"endpoint":          "/api/v1/orders",
				"requests_per_min": rand.Intn(200) + 50,
			}
		},
	},
	{
		Type: "error", Severity: "high",
		Builder: func() map[string]interface{} {
			return map[string]interface{}{
				"code":    "INTERNAL_ERROR",
				"message": "unexpected server error",
			}
		},
	},
	{
		Type: "degraded", Severity: "low",
		Builder: func() map[string]interface{} {
			return map[string]interface{}{
				"component": "cache",
				"latency_ms":  rand.Intn(500) + 100,
			}
		},
	},
}

func main() {
	cfg := config.Load()
	rand.Seed(time.Now().UnixNano())
	url := fmt.Sprintf("%s/api/v1/events", cfg.IngestionURL)
	client := &http.Client{Timeout: 10 * time.Second}

	log.Printf("event-generator started, target=%s, interval=%s", url, cfg.GeneratorInterval)

	for {
		if err := sendEvent(client, url); err != nil {
			log.Printf("send event: %v", err)
		}
		time.Sleep(cfg.GeneratorInterval)
	}
}

func sendEvent(client *http.Client, url string) error {
	et := eventTypes[rand.Intn(len(eventTypes))]
	payload, _ := json.Marshal(et.Builder())
	event := models.IncomingEvent{
		Source:     sources[rand.Intn(len(sources))],
		EventType:  et.Type,
		Severity:   et.Severity,
		OccurredAt: time.Now().UTC(),
		Payload:    payload,
	}
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	log.Printf("sent event: source=%s type=%s severity=%s", event.Source, event.EventType, event.Severity)
	return nil
}
