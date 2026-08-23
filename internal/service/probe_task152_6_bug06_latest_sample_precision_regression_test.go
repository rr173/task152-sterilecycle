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

func TestBug06_StatusPreservesLatestSamplePrecision(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "precision.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(db)
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "cycle", Name: "Precision cycle", Stages: []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 1, RequiredSensors: []string{"a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 1, RequiredSensors: []string{"a"}}}}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "cycle", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "batch", TemplateID: "cycle", StartedAt: time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	observed := time.Date(2026, 8, 22, 8, 1, 2, 345678901, time.FixedZone("device", 8*3600))
	if _, err = svc.AddSamples(ctx, "batch", []model.Sample{{SensorID: "a", Sequence: 1, ObservedAt: observed, Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"}}); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	status, err := service.New(db).Status(ctx, "batch")
	if err != nil {
		t.Fatal(err)
	}
	want := observed.UTC().Format(time.RFC3339Nano)
	if status.LatestSampleAt != want {
		t.Fatalf("latest_sample_at=%q want %q", status.LatestSampleAt, want)
	}
}
