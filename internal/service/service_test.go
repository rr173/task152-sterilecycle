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

func TestAddReviewPersistsFreshAnalysis(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "service.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}}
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
	}{{0, 100}, {60, 100}} {
		for _, sensor := range []string{"a", "b"} {
			data = append(data, model.Sample{SensorID: sensor, Sequence: int64(len(data) + 1), ObservedAt: base.Add(time.Duration(x.o) * time.Second), Temperature: x.t, PressureKPa: 200, ValveState: "closed", Unit: "C"})
		}
	}
	if _, err = svc.AddSamples(ctx, "b", data); err != nil {
		t.Fatal(err)
	}
	before, err := svc.Analysis(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if before.Version == 0 {
		t.Fatalf("baseline analysis not persisted: %+v", before)
	}
	// Confirming a sensor review must immediately produce and save a new analysis
	// version; otherwise the review conclusion is untraceable from the batch.
	review, after, err := svc.AddReview(ctx, "b", "a", "sensor drifted", "tester")
	if err != nil {
		t.Fatalf("add review: %v", err)
	}
	if review.ID == "" {
		t.Fatalf("review not created")
	}
	if after.Version <= before.Version {
		t.Fatalf("analysis not advanced: before=%d after=%d", before.Version, after.Version)
	}
	if after.BatchID != "b" {
		t.Fatalf("returned analysis is empty/unbound: %+v", after)
	}
	persisted, err := svc.Analysis(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Version != after.Version {
		t.Fatalf("analysis not persisted: returned=%d stored=%d", after.Version, persisted.Version)
	}
	batch, err := svc.Batch(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if batch.AnalysisVersion != after.Version {
		t.Fatalf("batch.analysis_version not updated: batch=%d analysis=%d", batch.AnalysisVersion, after.Version)
	}
}
