package service

import (
	"context"
	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func TestBatchBecomesReleasableAndFreezes(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "service.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a", "b"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-4 * time.Minute)
	var data []model.Sample
	for _, x := range []struct {
		o int
		t float64
	}{{0, 100}, {60, 100}, {90, 123}, {210, 123}} {
		for _, sensor := range []string{"a", "b"} {
			data = append(data, model.Sample{SensorID: sensor, Sequence: int64(len(data) + 1), ObservedAt: base.Add(time.Duration(x.o) * time.Second), Temperature: x.t, PressureKPa: 200, ValveState: "closed", Unit: "C"})
		}
	}
	if _, err = svc.AddSamples(ctx, "b", data); err != nil {
		t.Fatal(err)
	}
	b, err := svc.Batch(ctx, "b")
	if err != nil || b.Status != model.BatchReleasable {
		t.Fatalf("batch=%+v err=%v", b, err)
	}
	if _, err = svc.Release(ctx, "b", "tester"); err != nil {
		t.Fatal(err)
	}
	result, err := svc.AddSamples(ctx, "b", []model.Sample{{SensorID: "a", Sequence: 99, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}})
	if err != nil || !result[0].Deferred {
		t.Fatalf("late released result=%+v err=%v", result, err)
	}
}

func TestAddSamplesAcceptsEquivalentSensorUnitAndValveState(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "equiv.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"chamber-a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"chamber-a"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	// Field instruments report sensor/unit/valve_state with mixed case and surrounding whitespace.
	result, err := svc.AddSamples(ctx, "b", []model.Sample{{
		SensorID: "  CHAMBER-A ", Sequence: 1, ObservedAt: now,
		Temperature: 100, PressureKPa: 200, ValveState: " Closed ", Unit: " c",
	}})
	if err != nil {
		t.Fatalf("add samples: %v", err)
	}
	got := result[0].Sample
	if got.SensorID != "chamber-a" || got.Unit != "C" || got.ValveState != "closed" {
		t.Fatalf("normalized sample=%+v", got)
	}
}
