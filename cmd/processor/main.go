package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/event-monitoring/internal/config"
	"github.com/event-monitoring/internal/database"
	"github.com/event-monitoring/internal/kafka"
	"github.com/event-monitoring/internal/models"
	"github.com/event-monitoring/internal/repository"
	"github.com/event-monitoring/internal/rules"
	kafkago "github.com/segmentio/kafka-go"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	events := repository.NewEventRepository(pool)
	incidents := repository.NewIncidentRepository(pool)
	rulesRepo := repository.NewRuleRepository(pool)
	audit := repository.NewAuditRepository(pool)

	reader := kafka.NewReader(cfg.KafkaBrokers, cfg.KafkaTopic, "event-processor")
	defer reader.Close()

	log.Printf("event-processor started, topic=%s", cfg.KafkaTopic)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-quit:
			log.Println("shutting down processor")
			return
		default:
			readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			msg, err := reader.FetchMessage(readCtx)
			cancel()
			if err != nil {
				if readCtx.Err() != nil {
					continue
				}
				log.Printf("fetch message: %v", err)
				time.Sleep(time.Second)
				continue
			}

			if err := processMessage(ctx, msg, events, incidents, rulesRepo, audit); err != nil {
				log.Printf("process message: %v", err)
			}
			if err := reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("commit: %v", err)
			}
		}
	}
}

func processMessage(
	ctx context.Context,
	msg kafkago.Message,
	events *repository.EventRepository,
	incidents *repository.IncidentRepository,
	rulesRepo *repository.RuleRepository,
	audit *repository.AuditRepository,
) error {
	var event models.KafkaEventMessage
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	activeRules, err := rulesRepo.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list rules: %w", err)
	}

	incidentCreated := false
	var matchedRule *models.AnalysisRule

	for i := range activeRules {
		rule := activeRules[i]
		if rules.MatchEvent(event, rule) && isIncidentSeverityAllowed(rule.IncidentSeverity) {
			matchedRule = &rule
			title := fmt.Sprintf("%s: %s", event.Source, event.EventType)
			desc := fmt.Sprintf("Rule matched: %s", rule.Name)
			incID, err := incidents.Create(ctx, repository.CreateIncidentInput{
				EventID:     event.EventID,
				RuleID:      rule.ID,
				Title:       title,
				Description: desc,
				Severity:    rule.IncidentSeverity,
				Source:      event.Source,
			})
			if err != nil {
				return fmt.Errorf("create incident: %w", err)
			}
			incidentCreated = true
			_ = audit.Create(ctx, repository.AuditInput{
				UserEmail:  "system",
				Action:     "incident_created",
				EntityType: "incident",
				EntityID:   incID,
				Details: map[string]interface{}{
					"rule_id":   rule.ID,
					"rule_name": rule.Name,
					"event_id":  event.EventID,
				},
			})
			break
		}
	}

	status := models.EventStatusProcessed
	if incidentCreated {
		status = models.EventStatusIncidentCreated
	}
	if err := events.UpdateStatus(ctx, event.EventID, status); err != nil {
		return fmt.Errorf("update event status: %w", err)
	}

	details := map[string]interface{}{
		"event_id": event.EventID,
		"status":   status,
	}
	if matchedRule != nil {
		details["rule_id"] = matchedRule.ID
		details["rule_name"] = matchedRule.Name
	}
	_ = audit.Create(ctx, repository.AuditInput{
		UserEmail:  "system",
		Action:     "event_processed",
		EntityType: "event",
		EntityID:   event.EventID,
		Details:    details,
	})

	return nil
}

func isIncidentSeverityAllowed(severity string) bool {
	return severity == "high" || severity == "critical"
}
