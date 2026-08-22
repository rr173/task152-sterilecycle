package analyzer

import (
	"fmt"
	"strings"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

func Summary(analysis model.Analysis) string {
	parts := make([]string, 0, len(analysis.Stages))
	for _, stage := range analysis.Stages {
		piece := stage.StageName + ": " + string(stage.Status)
		if len(stage.Evidence) > 0 {
			piece += " (" + stage.Evidence[0].Code + ")"
		}
		parts = append(parts, piece)
	}
	return fmt.Sprintf("%s; %s", model.StatusExplanation(analysis.Status), strings.Join(parts, "; "))
}

func IgnoredSensors(reviews []model.Review) map[string]bool {
	out := map[string]bool{}
	for _, review := range reviews {
		if review.Status == model.ReviewConfirmed {
			out[review.SensorID] = true
		}
	}
	return out
}
