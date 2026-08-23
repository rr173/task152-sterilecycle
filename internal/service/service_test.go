package service

import (
	"context"
	"path/filepath"
	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
	"strings"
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

func TestStatusSnapshotPreservesSubsecondUTCAfterRestart(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "status.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(db)
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}}}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-2 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	observed := time.Now().UTC().Add(-30 * time.Second).Truncate(0).Add(987654321 * time.Nanosecond)
	if _, err = svc.AddSamples(ctx, "b", []model.Sample{{SensorID: "a", Sequence: 1, ObservedAt: observed, Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}}); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc = New(db)
	snap, err := svc.Status(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if snap.LatestSampleAt == "" {
		t.Fatal("status latest_sample_at is empty")
	}
	parsed, err := time.Parse(time.RFC3339Nano, snap.LatestSampleAt)
	if err != nil {
		t.Fatalf("status latest_sample_at is not RFC3339Nano: %q err=%v", snap.LatestSampleAt, err)
	}
	if !parsed.Equal(observed) {
		t.Fatalf("status latest_sample_at lost precision after restart: got=%q want=%v", snap.LatestSampleAt, observed.UTC())
	}
	if strings.HasSuffix(strings.TrimSuffix(snap.LatestSampleAt, "Z"), ".000") || !strings.Contains(snap.LatestSampleAt, ".") {
		t.Fatalf("status latest_sample_at is not subsecond-precise: %q", snap.LatestSampleAt)
	}
}
