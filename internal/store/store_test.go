package store

import (
	"context"
	"path/filepath"
	"sterilecycle/internal/model"
	"testing"
	"time"
)

func TestStorePersistsTemplateBatchAndSample(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cycle.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	tpl := model.Template{ID: "t", Version: 1, Name: "template", Status: model.TemplateEnabled, Stages: []model.StageRule{{Name: "one", MinTempC: 1, MaxTempC: 2, MinDurationSeconds: 1, RequiredSensors: []string{"s"}}, {Name: "two", MinTempC: 2, MaxTempC: 3, MinDurationSeconds: 1, RequiredSensors: []string{"s"}}}, CreatedAt: time.Now()}
	if err = s.CreateTemplate(ctx, tpl); err != nil {
		t.Fatal(err)
	}
	if err = s.CreateBatch(ctx, model.Batch{ID: "b", TemplateID: "t", TemplateVersion: 1, Status: model.BatchCollecting, StartedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	dup, err := s.InsertSample(ctx, model.Sample{BatchID: "b", SensorID: "s", Sequence: 1, ObservedAt: time.Now(), Temperature: 1.5, PressureKPa: 100, ValveState: "open", Unit: "C"}, false)
	if err != nil || dup {
		t.Fatalf("insert: %v dup=%v", err, dup)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.GetBatch(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	count, err := s.SampleCount(ctx, "b")
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}

func TestStorePreservesLatestSampleSubsecondUTC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cycle.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ts := time.Date(2026, 8, 23, 10, 11, 12, 345678901, time.UTC)
	if err = s.CreateBatch(ctx, model.Batch{ID: "b", TemplateID: "t", TemplateVersion: 1, Status: model.BatchCollecting, StartedAt: ts, LatestSampleAt: ts}); err != nil {
		t.Fatal(err)
	}
	if err = s.UpdateBatch(ctx, model.Batch{ID: "b", TemplateID: "t", TemplateVersion: 1, Status: model.BatchCollecting, StartedAt: ts, LatestSampleAt: ts.Add(123 * time.Millisecond)}); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.GetBatch(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	want := ts.Add(123 * time.Millisecond).UTC()
	if !got.LatestSampleAt.Equal(want) {
		t.Fatalf("latest_sample_at round-trip lost subsecond precision: got=%v want=%v", got.LatestSampleAt, want)
	}
	if !got.LatestSampleAt.UTC().Equal(want) {
		t.Fatalf("latest_sample_at not UTC after restart: got=%v", got.LatestSampleAt)
	}
}
