package model

import (
	"strings"
	"time"
)

func ValidateIdentifier(field, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return FieldError{Field: field, Message: "is required"}
	}
	if len(value) > 96 {
		return FieldError{Field: field, Message: "must not exceed 96 characters"}
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
			continue
		}
		return FieldError{Field: field, Message: "may contain only letters, digits, hyphen, and underscore"}
	}
	return nil
}

func ValidateBatchStart(req StartBatchRequest, now time.Time) error {
	if err := ValidateIdentifier("id", req.ID); err != nil {
		return err
	}
	if err := ValidateIdentifier("template_id", req.TemplateID); err != nil {
		return err
	}
	if !req.StartedAt.IsZero() && req.StartedAt.After(now.Add(5*time.Minute)) {
		return FieldError{Field: "started_at", Message: "cannot be too far in the future"}
	}
	return nil
}

func ValidateReviewInput(sensorID, reason, actor string) error {
	if err := ValidateIdentifier("sensor_id", sensorID); err != nil {
		return err
	}
	if strings.TrimSpace(reason) == "" {
		return FieldError{Field: "reason", Message: "is required"}
	}
	if len([]rune(reason)) > 500 {
		return FieldError{Field: "reason", Message: "must not exceed 500 characters"}
	}
	if strings.TrimSpace(actor) == "" {
		return FieldError{Field: "actor", Message: "is required"}
	}
	if len([]rune(actor)) > 96 {
		return FieldError{Field: "actor", Message: "must not exceed 96 characters"}
	}
	return nil
}

func ValidateReleaseInput(actor string) error {
	if strings.TrimSpace(actor) == "" {
		return FieldError{Field: "actor", Message: "is required"}
	}
	return nil
}

func CanonicalValveState(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "open", "closed", "venting", "unknown":
		return value, nil
	default:
		return "", FieldError{Field: "valve_state", Message: "must be open, closed, venting, or unknown"}
	}
}

// CanonicalSensorID trims surrounding whitespace and folds case so that
// equivalent sensor identifiers reported by field instruments (e.g. " Chamber-A ",
// "CHAMBER-A", "chamber-a") collapse to a single canonical form before the
// sample is processed or compared against template configuration.
func CanonicalSensorID(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "", FieldError{Field: "sensor_id", Message: "is required"}
	}
	return value, nil
}

// CanonicalUnit trims surrounding whitespace and folds case so that equivalent
// unit tokens (" c ", "c", "C") collapse to the canonical Celsius token "C".
func CanonicalUnit(value string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value != "C" {
		return "", FieldError{Field: "unit", Message: "must be C"}
	}
	return value, nil
}

func CopyEvidence(items []Evidence) []Evidence {
	out := make([]Evidence, len(items))
	copy(out, items)
	return out
}
