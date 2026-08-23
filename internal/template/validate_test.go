package template

import (
	"sterilecycle/internal/model"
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

func TestNormalizeStagesCanonicalizesSensorIDs(t *testing.T) {
	stages, err := NormalizeStages([]model.StageRule{{Name: "warm", RequiredSensors: []string{" Chamber-A ", "CHAMBER-A"}}})
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	got := stages[0].RequiredSensors
	if len(got) != 2 || got[0] != "chamber-a" || got[1] != "chamber-a" {
		t.Fatalf("sensors=%v want [chamber-a chamber-a]", got)
	}
	tpl := model.Template{Stages: stages}
	if !SensorKnown(tpl, "chamber-a") || SensorKnown(tpl, "chamber-b") {
		t.Fatal("sensor membership mismatch after normalization")
	}
}

func TestNormalizeStagesRejectsEmptySensorID(t *testing.T) {
	if _, err := NormalizeStages([]model.StageRule{{Name: "warm", RequiredSensors: []string{"  "}}}); err == nil {
		t.Fatal("expected validation error for empty sensor id")
	}
}
