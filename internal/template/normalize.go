package template

import (
	"sort"
	"strings"

	"sterilecycle/internal/model"
)

func NormalizeStages(input []model.StageRule) ([]model.StageRule, error) {
	out := make([]model.StageRule, len(input))
	for i, stage := range input {
		out[i] = stage
		out[i].Name = strings.TrimSpace(stage.Name)
		out[i].RequiredSensors = make([]string, len(stage.RequiredSensors))
		for n, sensor := range stage.RequiredSensors {
			canonical, err := model.CanonicalSensorID(sensor)
			if err != nil {
				return nil, err
			}
			out[i].RequiredSensors[n] = canonical
		}
		sort.Strings(out[i].RequiredSensors)
	}
	return out, nil
}

func RequiredSensors(stages []model.StageRule) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, stage := range stages {
		for _, sensor := range stage.RequiredSensors {
			if _, ok := seen[sensor]; !ok {
				seen[sensor] = struct{}{}
				out = append(out, sensor)
			}
		}
	}
	sort.Strings(out)
	return out
}

func FindStage(stages []model.StageRule, name string) (model.StageRule, bool) {
	for _, stage := range stages {
		if stage.Name == name {
			return stage, true
		}
	}
	return model.StageRule{}, false
}

func UsesSensor(stages []model.StageRule, sensor string) bool {
	for _, stage := range stages {
		for _, item := range stage.RequiredSensors {
			if item == sensor {
				return true
			}
		}
	}
	return false
}
