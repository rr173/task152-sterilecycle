package store

import (
	"context"
	"sterilecycle/internal/model"
	"path/filepath"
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

func TestLatestAcceptedSampleAtExcludesDeferred(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "latest.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.CreateBatch(ctx, model.Batch{ID: "b", TemplateID: "t", TemplateVersion: 1, Status: model.BatchCollecting, StartedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	// Empty batch reports no accepted sample.
	if got := s.LatestAcceptedSampleAt(ctx, "b"); got != "" {
		t.Fatalf("empty latest=%q", got)
	}
	// Sub-second timestamps where lexical order diverges from chronological
	// order: 0.9s must sort after 0.99s.
	ts := func(d time.Duration) time.Time { return time.Date(2026, 8, 23, 10, 0, 0, int(d), time.UTC) }
	samples := []struct {
		seq      int64
		observed time.Time
		deferred bool
	}{
		{1, ts(990 * time.Millisecond), false}, // .99s
		{2, ts(900 * time.Millisecond), false}, // .9s chronologically earlier but lexically later
		{3, ts(2 * time.Second), true},         // deferred audit sample, newest wall time
	}
	for _, row := range samples {
		if _, err = s.InsertSample(ctx, model.Sample{BatchID: "b", SensorID: "s", Sequence: row.seq, ObservedAt: row.observed, Temperature: 100, PressureKPa: 100, ValveState: "open", Unit: "C"}, row.deferred); err != nil {
			t.Fatalf("insert seq=%d: %v", row.seq, err)
		}
	}
	got := s.LatestAcceptedSampleAt(ctx, "b")
	want := ts(990 * time.Millisecond).Format(time.RFC3339Nano)
	if got != want {
		t.Fatalf("latest=%q want=%q (deferred must be excluded and time order must beat lexical)", got, want)
	}
}
