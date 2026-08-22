package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
)

func TestBug10_NormalizesInstrumentPayload(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "normalization.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil { t.Fatal(err) }
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil { t.Fatal(err) }
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-time.Minute)}); err != nil { t.Fatal(err) }
	items, err := svc.AddSamples(ctx, "b", []model.Sample{{SensorID: " a ", Sequence: 1, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 200, ValveState: " CLOSED ", Unit: " C "}})
	if err != nil { t.Fatalf("instrument payload with presentation whitespace must be accepted: %v", err) }
	if len(items) != 1 || items[0].Sample.SensorID != "a" || items[0].Sample.ValveState != "closed" || items[0].Sample.Unit != "C" { t.Fatalf("payload must be canonicalized, got %+v", items) }
}
