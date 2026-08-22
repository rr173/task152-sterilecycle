package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
)

func TestBug09_ReleasedSampleIsDeferred(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "released-sample.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a", "b"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil { t.Fatal(err) }
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil { t.Fatal(err) }
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-6 * time.Minute)}); err != nil { t.Fatal(err) }
	base := time.Now().Add(-5 * time.Minute)
	var samples []model.Sample
	for _, item := range []struct{ offset int; temperature float64 }{{0, 100}, {60, 100}, {90, 123}, {210, 123}} { for _, sensor := range []string{"a", "b"} { samples = append(samples, model.Sample{SensorID: sensor, Sequence: int64(len(samples)+1), ObservedAt: base.Add(time.Duration(item.offset)*time.Second), Temperature: item.temperature, PressureKPa: 200, ValveState: "closed", Unit: "C"}) } }
	if _, err = svc.AddSamples(ctx, "b", samples); err != nil { t.Fatal(err) }
	if _, err = svc.Release(ctx, "b", "operator"); err != nil { t.Fatal(err) }
	result, err := svc.AddSamples(ctx, "b", []model.Sample{{SensorID: "a", Sequence: 99, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}})
	if err != nil { t.Fatal(err) }
	if len(result) != 1 || !result[0].Deferred { t.Fatalf("released batch sample must be deferred, got %+v", result) }
	items, err := svc.Samples(ctx, "b", model.SampleScopeDeferred)
	if err != nil { t.Fatal(err) }
	if len(items) != 1 || items[0].Sequence != 99 { t.Fatalf("deferred audit view must retain late sample, got %+v", items) }
}
