package analyzer

import (
	"github.com/rr173/task152-sterilecycle/internal/model"
	"testing"
	"time"
)

func TestEvaluateReleasableSequence(t *testing.T) {
	tpl := model.Template{Stages: []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a", "b"}}}}
	base := time.Now().Add(-5 * time.Minute)
	var samples []model.Sample
	for _, point := range []struct {
		offset int
		temp   float64
	}{{0, 100}, {60, 100}, {90, 123}, {210, 123}} {
		for _, sensor := range []string{"a", "b"} {
			samples = append(samples, model.Sample{SensorID: sensor, ObservedAt: base.Add(time.Duration(point.offset) * time.Second), Temperature: point.temp})
		}
	}
	got := Evaluate(tpl, samples, nil, 1, time.Now())
	if got.Status != model.BatchReleasable {
		t.Fatalf("status=%s evidence=%+v", got.Status, got.Stages)
	}
}
func TestEvaluateMissingSensorNeedsReview(t *testing.T) {
	tpl := model.Template{Stages: []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a", "b"}}}}
	got := Evaluate(tpl, []model.Sample{{SensorID: "a", ObservedAt: time.Now(), Temperature: 100}}, nil, 1, time.Now())
	if got.Status != model.BatchReview {
		t.Fatalf("got %s", got.Status)
	}
}
