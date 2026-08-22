package template

import "github.com/rr173/task152-sterilecycle/internal/model"

func CanActivate(t model.Template) error {
	if t.Status == model.TemplateDisabled {
		return model.ErrConflict
	}
	return nil
}

func IsUsable(t model.Template) bool { return t.Status == model.TemplateEnabled }

func CopyRules(stages []model.StageRule) []model.StageRule {
	out := make([]model.StageRule, len(stages))
	for i, stage := range stages {
		out[i] = stage
		out[i].RequiredSensors = append([]string(nil), stage.RequiredSensors...)
	}
	return out
}
