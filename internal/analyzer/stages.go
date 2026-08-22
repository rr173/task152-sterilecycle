package analyzer

import (
	"sort"
	"time"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

func Evaluate(t model.Template, samples []model.Sample, ignored map[string]bool, version int, now time.Time) model.Analysis {
	samples = append([]model.Sample(nil), samples...)
	sort.SliceStable(samples, func(i, j int) bool { return samples[i].ObservedAt.Before(samples[j].ObservedAt) })
	decisions := make([]model.StageDecision, 0, len(t.Stages))
	previousEnd := time.Time{}
	for _, rule := range t.Stages {
		decision := evaluateStage(rule, samples, ignored, previousEnd)
		if decision.Status == model.StagePassed {
			_, qualityEvidence := QualityForStage(rule, samples, ignored)
			if len(qualityEvidence) > 0 {
				decision.Status = model.StageFailed
				decision.Evidence = append(decision.Evidence, qualityEvidence...)
			}
		}
		if decision.Status == model.StagePassed {
			previousEnd = decision.EndedAt
		}
		decisions = append(decisions, decision)
	}
	status := deriveBatchStatus(decisions)
	return model.Analysis{BatchID: "", Version: version, Status: status, Stages: decisions, CreatedAt: now.UTC()}
}

func evaluateStage(rule model.StageRule, samples []model.Sample, ignored map[string]bool, after time.Time) model.StageDecision {
	d := model.StageDecision{StageName: rule.Name, Status: model.StageNotStarted}
	bySensor := make(map[string][]model.Sample, len(rule.RequiredSensors))
	for _, sample := range samples {
		if !after.IsZero() && sample.ObservedAt.Before(after) {
			continue
		}
		if ignored[sample.SensorID] || sample.Temperature < rule.MinTempC || sample.Temperature > rule.MaxTempC {
			continue
		}
		for _, sensor := range rule.RequiredSensors {
			if sensor == sample.SensorID {
				bySensor[sensor] = append(bySensor[sensor], sample)
			}
		}
	}
	var start, end time.Time
	for _, sensor := range rule.RequiredSensors {
		items := bySensor[sensor]
		if len(items) == 0 {
			d.Status = model.StageInsufficient
			d.Evidence = append(d.Evidence, model.Evidence{Code: "missing_sensor", Message: "no in-range sample for required sensor", SensorID: sensor})
			continue
		}
		if start.IsZero() || items[0].ObservedAt.Before(start) {
			start = items[0].ObservedAt
		}
		if end.IsZero() || items[len(items)-1].ObservedAt.After(end) {
			end = items[len(items)-1].ObservedAt
		}
	}
	if len(d.Evidence) > 0 {
		return d
	}
	d.StartedAt, d.EndedAt = start, end
	d.DurationSeconds = int64(end.Sub(start).Seconds())
	if d.DurationSeconds < rule.MinDurationSeconds {
		d.Status = model.StageInsufficient
		d.Evidence = append(d.Evidence, model.Evidence{Code: "duration_short", Message: "stage duration is below its required minimum"})
		return d
	}
	d.Status = model.StagePassed
	return d
}

func deriveBatchStatus(stages []model.StageDecision) model.BatchStatus {
	for _, stage := range stages {
		if stage.Status == model.StageFailed {
			return model.BatchNeedsRedo
		}
		if stage.Status == model.StageInsufficient || stage.Status == model.StageNotStarted {
			return model.BatchReview
		}
	}
	return model.BatchReleasable
}
