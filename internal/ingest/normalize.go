package ingest

import (
	"math"
	"time"

	"sterilecycle/internal/model"
)

func Normalize(sample model.Sample, now time.Time) (model.Sample, error) {
	var err error
	sample.SensorID, err = model.CanonicalSensorID(sample.SensorID)
	if err != nil {
		return sample, err
	}
	if sample.BatchID == "" {
		return sample, model.FieldError{Field: "sensor_id", Message: "and batch_id are required"}
	}
	if sample.Sequence <= 0 {
		return sample, model.FieldError{Field: "sequence", Message: "must be positive"}
	}
	if sample.ObservedAt.IsZero() || sample.ObservedAt.After(now.Add(5*time.Minute)) {
		return sample, model.FieldError{Field: "observed_at", Message: "is invalid or too far in the future"}
	}
	sample.Unit, err = model.CanonicalUnit(sample.Unit)
	if err != nil {
		return sample, err
	}
	if math.IsNaN(sample.Temperature) || math.IsInf(sample.Temperature, 0) || sample.Temperature < -50 || sample.Temperature > 250 {
		return sample, model.FieldError{Field: "temperature_c", Message: "is outside the supported instrument range"}
	}
	if math.IsNaN(sample.PressureKPa) || math.IsInf(sample.PressureKPa, 0) || sample.PressureKPa < 0 || sample.PressureKPa > 1000 {
		return sample, model.FieldError{Field: "pressure_kpa", Message: "is invalid"}
	}
	sample.ValveState, err = model.CanonicalValveState(sample.ValveState)
	if err != nil {
		return sample, err
	}
	return sample, nil
}
