package template

import (
	"github.com/rr173/task152-sterilecycle/internal/model"
	"testing"
)

func TestValidateCreateRejectsDuplicateSensor(t *testing.T) {
	err := ValidateCreate(model.CreateTemplateRequest{ID: "a", Name: "x", Stages: []model.StageRule{{Name: "one", MinTempC: 1, MaxTempC: 2, MinDurationSeconds: 1, RequiredSensors: []string{"s", "s"}}, {Name: "two", MinTempC: 2, MaxTempC: 3, MinDurationSeconds: 1, RequiredSensors: []string{"s"}}}})
	if err == nil {
		t.Fatal("expected validation error")
	}
}
func TestSensorKnown(t *testing.T) {
	tpl := model.Template{Stages: []model.StageRule{{RequiredSensors: []string{"a"}}}}
	if !SensorKnown(tpl, "a") || SensorKnown(tpl, "missing") {
		t.Fatal("sensor membership mismatch")
	}
}
