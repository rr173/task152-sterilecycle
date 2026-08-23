package service

import (
	"context"
	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
	"path/filepath"
	"testing"
	"time"
)

func seedReleasableBatch(t *testing.T, ctx context.Context, svc *Service) {
	t.Helper()
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a", "b"}}}
	if _, err := svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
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
	if _, err := svc.AddSamples(ctx, "b", data); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseReportLinkedToBatchInStatusAndOverview(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "release.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	seedReleasableBatch(t, ctx, svc)

	report, err := svc.Release(ctx, "b", "tester")
	if err != nil {
		t.Fatal(err)
	}

	// The released report must carry its owning batch id.
	if report.BatchID != "b" {
		t.Fatalf("released report batch_id=%q want %q", report.BatchID, "b")
	}

	// Status snapshot (used by status queries) must surface the released report id.
	snapshot, err := svc.Status(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ReleasedReport != report.ID {
		t.Fatalf("status released_report_id=%q want %q", snapshot.ReleasedReport, report.ID)
	}

	// Batch detail (overview) must surface the released report itself.
	overview, err := svc.Overview(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if overview.Report == nil {
		t.Fatalf("overview report is missing")
	}
	if overview.Report.ID != report.ID || overview.Report.BatchID != "b" {
		t.Fatalf("overview report=%+v want id=%q batch_id=%q", overview.Report, report.ID, "b")
	}

	// The reports listing for the batch must include the released report.
	reports, err := svc.Reports(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 || reports[0].ID != report.ID || reports[0].BatchID != "b" {
		t.Fatalf("reports=%+v want single report id=%q batch_id=%q", reports, report.ID, "b")
	}
}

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
