package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/ingest"
	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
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

// TestStatusReportsLatestAcceptedSample covers the operational requirement
// that the batch status query surfaces the collection time of the most recent
// accepted sample. Accepted samples are those admitted into the cycle; a
// deferred audit sample (arriving out of the recovery window) must never be
// reported as live progress.
func TestStatusReportsLatestAcceptedSample(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 1, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 1, RequiredSensors: []string{"a", "b"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-20 * time.Minute)}); err != nil {
		t.Fatal(err)
	}

	// Before any accepted sample the status reports no collection time.
	if snap, err := svc.Status(ctx, "b"); err != nil || snap.LatestSampleAt != "" {
		t.Fatalf("empty status=%+v err=%v", snap, err)
	}

	base := time.Now().Add(-4 * time.Minute).UTC()
	early := base.Add(30 * time.Second)
	latest := base.Add(2 * time.Minute)
	data := []model.Sample{
		{SensorID: "a", Sequence: 1, ObservedAt: early, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 2, ObservedAt: early, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"},
		{SensorID: "a", Sequence: 3, ObservedAt: latest, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"},
		{SensorID: "b", Sequence: 4, ObservedAt: latest, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"},
	}
	if _, err = svc.AddSamples(ctx, "b", data); err != nil {
		t.Fatal(err)
	}

	snap, err := svc.Status(ctx, "b")
	if err != nil {
		t.Fatalf("status err=%v", err)
	}
	if snap.LatestSampleAt == "" {
		t.Fatal("status shows no latest sample time after accepted samples")
	}
	want := latest.Format(time.RFC3339Nano)
	if snap.LatestSampleAt != want {
		t.Fatalf("latest=%q want=%q", snap.LatestSampleAt, want)
	}

	// A deferred audit sample lands far outside the recovery window relative to
	// the latest accepted sample. It must be excluded from progress and not
	// advance the reported collection time.
	deferred := latest.Add(-ingest.RecoveryWindow).Add(-1 * time.Second) // earlier than latest-15m
	if !deferred.Before(latest.Add(-ingest.RecoveryWindow)) {
		t.Fatalf("deferred fixture not outside window: %v", deferred)
	}
	res, err := svc.AddSamples(ctx, "b", []model.Sample{{SensorID: "a", Sequence: 9, ObservedAt: deferred, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}})
	if err != nil || !res[0].Deferred {
		t.Fatalf("expected deferred sample result=%+v err=%v", res, err)
	}
	snap2, err := svc.Status(ctx, "b")
	if err != nil {
		t.Fatalf("status after deferred err=%v", err)
	}
	if snap2.LatestSampleAt != want {
		t.Fatalf("deferred sample advanced status latest=%q want=%q", snap2.LatestSampleAt, want)
	}
	// The persisted batch record must keep the accepted sample time too, so
	// restarts and the batch overview keep showing live progress.
	b, err := svc.Batch(ctx, "b")
	if err != nil {
		t.Fatalf("batch err=%v", err)
	}
	if !b.LatestSampleAt.Equal(latest) {
		t.Fatalf("batch latest=%v want=%v", b.LatestSampleAt, latest)
	}
}
