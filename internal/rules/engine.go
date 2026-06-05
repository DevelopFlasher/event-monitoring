package rules

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/event-monitoring/internal/models"
)

func MatchEvent(event models.KafkaEventMessage, rule models.AnalysisRule) bool {
	if !rule.IsActive {
		return false
	}
	if rule.EventType != nil && *rule.EventType != "" && *rule.EventType != event.EventType {
		return false
	}
	if rule.Severity != nil && *rule.Severity != "" && *rule.Severity != event.Severity {
		return false
	}
	for _, cond := range rule.Conditions {
		if !evaluateCondition(event, cond) {
			return false
		}
	}
	return len(rule.Conditions) > 0
}

func evaluateCondition(event models.KafkaEventMessage, cond models.RuleCondition) bool {
	actual, ok := resolveField(event, cond.Field)
	if !ok {
		return false
	}
	return compare(actual, cond.Operator, cond.Value)
}

func resolveField(event models.KafkaEventMessage, field string) (interface{}, bool) {
	switch field {
	case "source":
		return event.Source, true
	case "event_type":
		return event.EventType, true
	case "severity":
		return event.Severity, true
	default:
		if strings.HasPrefix(field, "payload.") {
			key := strings.TrimPrefix(field, "payload.")
			var payload map[string]interface{}
			if err := json.Unmarshal(event.Payload, &payload); err != nil {
				return nil, false
			}
			v, ok := payload[key]
			return v, ok
		}
		return nil, false
	}
}

func compare(actual interface{}, operator string, expected interface{}) bool {
	switch operator {
	case "equals":
		return valuesEqual(actual, expected)
	case "not_equals":
		return !valuesEqual(actual, expected)
	case "greater_than":
		return toFloat(actual) > toFloat(expected)
	case "less_than":
		return toFloat(actual) < toFloat(expected)
	case "contains":
		return strings.Contains(fmt.Sprint(actual), fmt.Sprint(expected))
	default:
		return false
	}
}

func valuesEqual(a, b interface{}) bool {
	if fa, fb := toFloat(a), toFloat(b); !isNaN(fa) && !isNaN(fb) {
		return fa == fb
	}
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func toFloat(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		f, err := strconv.ParseFloat(x, 64)
		if err != nil {
			return math.NaN()
		}
		return f
	default:
		f, err := strconv.ParseFloat(fmt.Sprint(v), 64)
		if err != nil {
			return math.NaN()
		}
		return f
	}
}

func isNaN(f float64) bool {
	return math.IsNaN(f)
}
