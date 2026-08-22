package analyzer

import (
	"math"
	"sort"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

type SensorQuality struct {
	SensorID string  `json:"sensor_id"`
	Count    int     `json:"count"`
	Minimum  float64 `json:"minimum_c"`
	Maximum  float64 `json:"maximum_c"`
	Average  float64 `json:"average_c"`
}

func QualityForStage(rule model.StageRule, samples []model.Sample, ignored map[string]bool) ([]SensorQuality, []model.Evidence) {
	bySensor := map[string][]float64{}
	allowed := map[string]bool{}
	for _, sensor := range rule.RequiredSensors {
		allowed[sensor] = true
	}
	for _, sample := range samples {
		if !allowed[sample.SensorID] || ignored[sample.SensorID] || sample.Temperature < rule.MinTempC || sample.Temperature > rule.MaxTempC {
			continue
		}
		bySensor[sample.SensorID] = append(bySensor[sample.SensorID], sample.Temperature)
	}
	qualities := make([]SensorQuality, 0, len(rule.RequiredSensors))
	averages := make([]float64, 0, len(rule.RequiredSensors))
	for _, sensor := range rule.RequiredSensors {
		values := bySensor[sensor]
		if len(values) == 0 {
			continue
		}
		minimum, maximum, total := values[0], values[0], 0.0
		for _, value := range values {
			minimum = math.Min(minimum, value)
			maximum = math.Max(maximum, value)
			total += value
		}
		average := total / float64(len(values))
		qualities = append(qualities, SensorQuality{SensorID: sensor, Count: len(values), Minimum: minimum, Maximum: maximum, Average: average})
		averages = append(averages, average)
	}
	sort.Slice(qualities, func(i, j int) bool { return qualities[i].SensorID < qualities[j].SensorID })
	if len(averages) < 2 {
		return qualities, nil
	}
	minimum, maximum := averages[0], averages[0]
	for _, average := range averages {
		minimum = math.Min(minimum, average)
		maximum = math.Max(maximum, average)
	}
	if maximum-minimum > 6 {
		return qualities, []model.Evidence{{Code: "sensor_divergence", Message: "required sensors disagree by more than 6°C during the stage"}}
	}
	return qualities, nil
}

func HasConfirmedExclusion(reviews []model.Review, sensor string) bool {
	for _, review := range reviews {
		if review.SensorID == sensor && review.Status == model.ReviewConfirmed {
			return true
		}
	}
	return false
}

func StageDurationLabel(seconds int64) string {
	if seconds <= 0 {
		return "no completed duration"
	}
	return fmtDuration(seconds)
}

func fmtDuration(seconds int64) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	rest := seconds % 60
	if hours > 0 {
		return itoa(hours) + "h " + itoa(minutes) + "m"
	}
	if minutes > 0 {
		return itoa(minutes) + "m " + itoa(rest) + "s"
	}
	return itoa(rest) + "s"
}
func itoa(value int64) string {
	if value == 0 {
		return "0"
	}
	var data [20]byte
	i := len(data)
	for value > 0 {
		i--
		data[i] = byte('0' + value%10)
		value /= 10
	}
	return string(data[i:])
}
