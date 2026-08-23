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

// TestBatchBindsTemplateVersionAtStart locks in the template version that was
// enabled when the batch started. A newer template version created mid-batch
// must never re-route sample admission onto the new version: a sample from a
// sensor that the original version recognizes stays accepted.
func TestBatchBindsTemplateVersionAtStart(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "bound.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"chamber-a", "chamber-b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"chamber-a", "chamber-b"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "tpl", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "tpl", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "batch", TemplateID: "tpl", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Batch(ctx, "batch")
	if err != nil {
		t.Fatal(err)
	}
	if batch.TemplateVersion != 1 {
		t.Fatalf("batch bound template version = %d, want 1", batch.TemplateVersion)
	}
	// Mid-batch a new template version is created and activated; it swaps the
	// sensor roster so "chamber-b" is no longer recognized.
	newRules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"chamber-a", "chamber-c"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"chamber-a", "chamber-c"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "tpl", Name: "T", Stages: newRules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "tpl", 2); err != nil {
		t.Fatal(err)
	}
	// The running batch must still use the original version, so a sample from
	// "chamber-b" (valid under v1, dropped in v2) is admitted rather than
	// rejected as an unknown sensor.
	base := time.Now().Add(-4 * time.Minute)
	sample := model.Sample{SensorID: "chamber-b", Sequence: 1, ObservedAt: base, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}
	if _, err = svc.AddSamples(ctx, "batch", []model.Sample{sample}); err != nil {
		t.Fatalf("sample from original-version sensor rejected after newer version created: %v", err)
	}
	batch, err = svc.Batch(ctx, "batch")
	if err != nil {
		t.Fatal(err)
	}
	if batch.TemplateVersion != 1 {
		t.Fatalf("batch template version drifted to %d, want to stay bound at 1", batch.TemplateVersion)
	}
}
