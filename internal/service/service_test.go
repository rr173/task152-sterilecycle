package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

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

// buildReleasableBatch seeds a template, batch, and samples that satisfy every
// stage so the batch becomes releasable. It returns a helper that writes a
// fresh late sample and reports whether it was deferred.
func buildReleasableBatch(t *testing.T, svc *Service) {
	t.Helper()
	ctx := context.Background()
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
	if b, err := svc.Batch(ctx, "b"); err != nil || b.Status != model.BatchReleasable {
		t.Fatalf("batch=%+v err=%v", b, err)
	}
}

func lateSample(seq int64) model.Sample {
	return model.Sample{SensorID: "a", Sequence: seq, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 200, ValveState: "closed", Unit: "C"}
}

// TestVoidFreezesBatchAndIsolatesLateSamples guards the void contract: a voided
// batch must read back as voided (not released), the audit trail must record
// the void reason under the batch_voided action, and any sample uploaded after
// voiding must be deferred rather than treated as active evidence.
func TestVoidFreezesBatchAndIsolatesLateSamples(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "void.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	buildReleasableBatch(t, svc)

	// A fresh sample before voiding is active (sanity check that the fixture is not already final).
	if res, err := svc.AddSamples(ctx, "b", []model.Sample{lateSample(80)}); err != nil || res[0].Deferred {
		t.Fatalf("pre-void sample should be active: res=%+v err=%v", res, err)
	}

	batch, err := svc.Void(ctx, "b", "qa", "out-of-spec temperature during hold")
	if err != nil {
		t.Fatal(err)
	}
	if batch.Status != model.BatchVoided {
		t.Fatalf("voided batch status=%s want voided", batch.Status)
	}
	// Must persist as voided — the previous bug read it back as released.
	batch, err = svc.Batch(ctx, "b")
	if err != nil || batch.Status != model.BatchVoided {
		t.Fatalf("reloaded batch status=%s want voided err=%v", batch.Status, err)
	}

	// Audit trail must distinguish void from release and carry the reason.
	events, err := svc.Audit(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, ev := range events {
		if ev.Action == "batch_voided" && ev.Detail == "voided by qa: out-of-spec temperature during hold" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("void audit event missing or mislabeled: %+v", events)
	}

	// Samples uploaded after voiding must be deferred so the frozen report is untouched.
	res, err := svc.AddSamples(ctx, "b", []model.Sample{lateSample(99)})
	if err != nil {
		t.Fatalf("post-void sample insert err=%v", err)
	}
	if !res[0].Deferred {
		t.Fatalf("post-void sample must be deferred: %+v", res[0])
	}
	if b, err := svc.Batch(ctx, "b"); err != nil || b.Status != model.BatchVoided {
		t.Fatalf("batch status changed after late sample: %+v err=%v", b, err)
	}

	// Voiding is terminal: a second void, a release, and a review must all be refused.
	if _, err := svc.Void(ctx, "b", "qa", "again"); !errors.Is(err, model.ErrBatchFinal) {
		t.Fatalf("re-void err=%v want ErrBatchFinal", err)
	}
	if _, err := svc.Release(ctx, "b", "qa"); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("release-voided err=%v want ErrConflict", err)
	}
	if _, _, err := svc.AddReview(ctx, "b", "a", "reason", "qa"); !errors.Is(err, model.ErrBatchFinal) {
		t.Fatalf("review-voided err=%v want ErrBatchFinal", err)
	}
}

// TestVoidRejectsEmptyReason ensures the void reason is captured, not silently
// dropped — the same reason that must surface in the audit trail.
func TestVoidRejectsEmptyReason(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "void-reason.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	buildReleasableBatch(t, svc)
	if _, err := svc.Void(ctx, "b", "qa", "  "); err == nil {
		t.Fatal("expected empty reason to be rejected")
	}
	if b, err := svc.Batch(ctx, "b"); err != nil || b.Status != model.BatchReleasable {
		t.Fatalf("batch should remain releasable after rejected void: %+v err=%v", b, err)
	}
}
