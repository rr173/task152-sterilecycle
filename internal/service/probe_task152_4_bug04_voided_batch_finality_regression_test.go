package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/demo"
	"sterilecycle/internal/model"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
)

func TestBug04_VoidedBatchRemainsFinal(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "void-finality.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	if _, err := demo.Seed(ctx, svc); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Void(ctx, "example-cycle", "quality-operator", "cycle chamber breached"); err != nil {
		t.Fatal(err)
	}
	batch, err := svc.Batch(ctx, "example-cycle")
	if err != nil {
		t.Fatal(err)
	}
	if batch.Status != model.BatchVoided {
		t.Errorf("persisted status=%q want %q", batch.Status, model.BatchVoided)
	}
	audit, err := svc.Audit(ctx, "example-cycle")
	if err != nil {
		t.Fatal(err)
	}
	if len(audit) == 0 || audit[len(audit)-1].Action != "batch_voided" {
		t.Errorf("last audit=%+v want batch_voided", audit)
	}
	result, err := svc.AddSamples(ctx, "example-cycle", []model.Sample{{SensorID: "chamber-a", Sequence: 97, ObservedAt: time.Now().UTC(), Temperature: 100, PressureKPa: 220, ValveState: "closed", Unit: "C"}})
	if err != nil {
		t.Errorf("late sample returned error: %v", err)
	} else if len(result) != 1 || !result[0].Deferred {
		t.Errorf("late sample result=%+v want deferred", result)
	}
}
