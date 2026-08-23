package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
)

func TestBug07_ConfirmedReviewRefreshesAnalysis(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "review-refresh.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a", "b"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil { t.Fatal(err) }
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil { t.Fatal(err) }
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b", TemplateID: "t", StartedAt: time.Now().Add(-6 * time.Minute)}); err != nil { t.Fatal(err) }
	base := time.Now().Add(-5 * time.Minute)
	var samples []model.Sample
	for _, item := range []struct{ offset int; temperature float64 }{{0, 100}, {60, 100}, {90, 123}, {210, 123}} {
		for _, sensor := range []string{"a", "b"} {
			samples = append(samples, model.Sample{SensorID: sensor, Sequence: int64(len(samples) + 1), ObservedAt: base.Add(time.Duration(item.offset) * time.Second), Temperature: item.temperature, PressureKPa: 200, ValveState: "closed", Unit: "C"})
		}
	}
	if _, err = svc.AddSamples(ctx, "b", samples); err != nil { t.Fatal(err) }
	if _, analysis, err := svc.AddReview(ctx, "b", "a", "calibration hold", "operator"); err != nil { t.Fatal(err) } else if analysis.Version != 2 { t.Fatalf("review must return refreshed analysis version, got %+v", analysis) }
	if persisted, err := svc.Analysis(ctx, "b"); err != nil { t.Fatal(err) } else if persisted.Version != 2 { t.Fatalf("review must persist refreshed analysis version, got %+v", persisted) }
}
