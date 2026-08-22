package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
)

func TestBug05_BatchKeepsStartedTemplateVersion(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "template-version.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	v1 := []model.StageRule{{Name: "warm", MinTempC: 95, MaxTempC: 105, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 125, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}}
	if _, err := svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "cycle", Name: "Version one", Stages: v1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ActivateTemplate(ctx, "cycle", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartBatch(ctx, model.StartBatchRequest{ID: "batch", TemplateID: "cycle", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	v2 := []model.StageRule{{Name: "warm", MinTempC: 95, MaxTempC: 105, MinDurationSeconds: 60, RequiredSensors: []string{"x", "y"}}, {Name: "hold", MinTempC: 120, MaxTempC: 125, MinDurationSeconds: 60, RequiredSensors: []string{"x", "y"}}}
	if _, err := svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "cycle", Name: "Version two", Stages: v2}); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-4 * time.Minute)
	data := []model.Sample{
		{SensorID: "a", Sequence: 1, ObservedAt: base, Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 1, ObservedAt: base, Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "a", Sequence: 2, ObservedAt: base.Add(time.Minute), Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 2, ObservedAt: base.Add(time.Minute), Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "a", Sequence: 3, ObservedAt: base.Add(90 * time.Second), Temperature: 123, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 3, ObservedAt: base.Add(90 * time.Second), Temperature: 123, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "a", Sequence: 4, ObservedAt: base.Add(150 * time.Second), Temperature: 123, PressureKPa: 220, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 4, ObservedAt: base.Add(150 * time.Second), Temperature: 123, PressureKPa: 220, ValveState: "closed", Unit: "C"},
	}
	if _, err := svc.AddSamples(ctx, "batch", data); err != nil {
		t.Fatalf("samples for the started template were rejected: %v", err)
	}
	batch, err := svc.Batch(ctx, "batch")
	if err != nil {
		t.Fatal(err)
	}
	if batch.TemplateVersion != 1 {
		t.Fatalf("template version=%d want 1", batch.TemplateVersion)
	}
	if batch.Status != model.BatchReleasable {
		t.Fatalf("batch status=%q want %q", batch.Status, model.BatchReleasable)
	}
}
