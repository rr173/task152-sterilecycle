package demo

import (
	"context"
	"time"

	"github.com/rr173/task152-sterilecycle/internal/model"
	"github.com/rr173/task152-sterilecycle/internal/service"
)

type Result struct {
	BatchID         string            `json:"batch_id"`
	Status          model.BatchStatus `json:"status"`
	AnalysisVersion int               `json:"analysis_version"`
}

func Seed(ctx context.Context, svc *service.Service) (Result, error) {
	if existing, existingErr := svc.Batch(ctx, "example-cycle"); existingErr == nil {
		return Result{BatchID: existing.ID, Status: existing.Status, AnalysisVersion: existing.AnalysisVersion}, nil
	}
	_, err := svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "example-template", Name: "三段式无菌循环", Stages: []model.StageRule{{Name: "preheat", MinTempC: 95, MaxTempC: 105, MinDurationSeconds: 60, RequiredSensors: []string{"chamber-a", "chamber-b"}}, {Name: "sterilize", MinTempC: 121, MaxTempC: 125, MinDurationSeconds: 120, RequiredSensors: []string{"chamber-a", "chamber-b"}}, {Name: "cooldown", MinTempC: 60, MaxTempC: 80, MinDurationSeconds: 60, RequiredSensors: []string{"chamber-a", "chamber-b"}}}})
	if err == nil {
		_, err = svc.ActivateTemplate(ctx, "example-template", 1)
	}
	if err != nil && err != model.ErrConflict {
		return Result{}, err
	}
	_, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "example-cycle", TemplateID: "example-template", StartedAt: time.Now().Add(-6 * time.Minute)})
	if err != nil {
		return Result{}, err
	}
	base := time.Now().Add(-5 * time.Minute).UTC()
	var samples []model.Sample
	seq := int64(1)
	for _, row := range []struct {
		offset int
		temp   float64
	}{{0, 100}, {60, 100}, {90, 123}, {210, 123}, {240, 70}, {300, 70}} {
		for _, sensor := range []string{"chamber-a", "chamber-b"} {
			samples = append(samples, model.Sample{SensorID: sensor, Sequence: seq, ObservedAt: base.Add(time.Duration(row.offset) * time.Second), Temperature: row.temp, PressureKPa: 220, ValveState: "closed", Unit: "C"})
			seq++
		}
	}
	if _, err = svc.AddSamples(ctx, "example-cycle", samples); err != nil {
		return Result{}, err
	}
	b, err := svc.Batch(ctx, "example-cycle")
	if err != nil {
		return Result{}, err
	}
	return Result{BatchID: b.ID, Status: b.Status, AnalysisVersion: b.AnalysisVersion}, nil
}
