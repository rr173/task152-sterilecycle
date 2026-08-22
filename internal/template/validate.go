package template

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

func ValidateCreate(req model.CreateTemplateRequest) error {
	if strings.TrimSpace(req.ID) == "" {
		return model.FieldError{Field: "id", Message: "is required"}
	}
	if strings.TrimSpace(req.Name) == "" {
		return model.FieldError{Field: "name", Message: "is required"}
	}
	if len(req.Stages) < 2 {
		return model.FieldError{Field: "stages", Message: "must contain at least two ordered stages"}
	}
	seenStages := map[string]bool{}
	for i, stage := range req.Stages {
		if strings.TrimSpace(stage.Name) == "" || seenStages[stage.Name] {
			return model.FieldError{Field: "stages", Message: fmt.Sprintf("stage %d must have a unique name", i)}
		}
		seenStages[stage.Name] = true
		if stage.MinTempC >= stage.MaxTempC {
			return model.FieldError{Field: "stages", Message: stage.Name + " has an invalid temperature interval"}
		}
		if stage.MinDurationSeconds <= 0 {
			return model.FieldError{Field: "stages", Message: stage.Name + " must require a positive duration"}
		}
		if len(stage.RequiredSensors) == 0 {
			return model.FieldError{Field: "stages", Message: stage.Name + " must require at least one sensor"}
		}
		sensors := append([]string(nil), stage.RequiredSensors...)
		sort.Strings(sensors)
		for n, sensor := range sensors {
			if sensor == "" || (n > 0 && sensor == sensors[n-1]) {
				return model.FieldError{Field: "stages", Message: stage.Name + " contains an invalid sensor list"}
			}
		}
	}
	return nil
}

func SensorKnown(t model.Template, sensorID string) bool {
	for _, stage := range t.Stages {
		for _, sensor := range stage.RequiredSensors {
			if sensor == sensorID {
				return true
			}
		}
	}
	return false
}
