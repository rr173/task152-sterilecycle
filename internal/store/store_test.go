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

func TestListSampleRecordsSeparatesActiveAndDeferred(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "scopes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.CreateBatch(ctx, model.Batch{ID: "b", TemplateID: "t", TemplateVersion: 1, Status: model.BatchCollecting, StartedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	active := model.Sample{BatchID: "b", SensorID: "s", Sequence: 1, ObservedAt: now, Temperature: 1, PressureKPa: 100, ValveState: "open", Unit: "C"}
	deferred := model.Sample{BatchID: "b", SensorID: "s", Sequence: 2, ObservedAt: now, Temperature: 2, PressureKPa: 100, ValveState: "open", Unit: "C"}
	if _, err = s.InsertSample(ctx, active, false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InsertSample(ctx, deferred, true); err != nil {
		t.Fatal(err)
	}
	all, err := s.ListSampleRecords(ctx, "b", model.SampleScopeAll)
	if err != nil || len(all) != 2 {
		t.Fatalf("all: %v len=%d", err, len(all))
	}
	gotActive, err := s.ListSampleRecords(ctx, "b", model.SampleScopeActive)
	if err != nil || len(gotActive) != 1 || gotActive[0].Sequence != 1 || gotActive[0].Deferred {
		t.Fatalf("active: %v %+v", err, gotActive)
	}
	gotDeferred, err := s.ListSampleRecords(ctx, "b", model.SampleScopeDeferred)
	if err != nil || len(gotDeferred) != 1 || gotDeferred[0].Sequence != 2 || !gotDeferred[0].Deferred {
		t.Fatalf("deferred: %v %+v", err, gotDeferred)
	}
}
