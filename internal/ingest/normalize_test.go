package ingest

import (
	"sterilecycle/internal/model"
	"testing"
	"time"
)

func TestNormalizeRequiresCelsius(t *testing.T) {
	_, err := Normalize(model.Sample{BatchID: "b", SensorID: "s", Sequence: 1, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 100, ValveState: "open", Unit: "F"}, time.Now())
	if err == nil {
		t.Fatal("expected invalid unit")
	}
}
func TestIsDeferred(t *testing.T) {
	batch := model.Batch{LatestSampleAt: time.Now()}
	if !IsDeferred(batch, model.Sample{ObservedAt: time.Now().Add(-RecoveryWindow - time.Second)}) {
		t.Fatal("expected deferred")
	}
}

func TestNormalizeCanonicalizesEquivalentFields(t *testing.T) {
	now := time.Now()
	in := model.Sample{
		BatchID:     "b",
		SensorID:    "  Chamber-A ",
		Sequence:    1,
		ObservedAt:  now,
		Temperature: 100,
		PressureKPa: 100,
		ValveState:  "  OPEN ",
		Unit:        " c ",
	}
	out, err := Normalize(in, now)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if out.SensorID != "chamber-a" {
		t.Fatalf("sensor_id=%q want chamber-a", out.SensorID)
	}
	if out.Unit != "C" {
		t.Fatalf("unit=%q want C", out.Unit)
	}
	if out.ValveState != "open" {
		t.Fatalf("valve_state=%q want open", out.ValveState)
	}
}

func TestNormalizeAcceptsLowercaseCelsius(t *testing.T) {
	now := time.Now()
	if _, err := Normalize(model.Sample{BatchID: "b", SensorID: "s", Sequence: 1, ObservedAt: now, Temperature: 100, PressureKPa: 100, ValveState: "closed", Unit: "c"}, now); err != nil {
		t.Fatalf("normalize: %v", err)
	}
}

func TestNormalizeRejectsEmptySensorID(t *testing.T) {
	now := time.Now()
	_, err := Normalize(model.Sample{BatchID: "b", SensorID: "  ", Sequence: 1, ObservedAt: now, Temperature: 100, PressureKPa: 100, ValveState: "open", Unit: "C"}, now)
	if err == nil {
		t.Fatal("expected invalid sensor_id")
	}
}
