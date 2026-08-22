package ingest

import (
	"github.com/rr173/task152-sterilecycle/internal/model"
	"testing"
	"time"
)

func TestNormalizeRequiresCelsius(t *testing.T) {
	_, err := Normalize(model.Sample{BatchID: "b", SensorID: "s", Sequence: 1, ObservedAt: time.Now(), Temperature: 100, PressureKPa: 100, ValveState: "open", Unit: "F"}, time.Now())
	if err == nil {
		t.Fatal("expected invalid unit")
	}
}
func TestIsDeferred(t *testing.T) {
	batch := model.Batch{LatestSampleAt: time.Now()}
	if !IsDeferred(batch, model.Sample{ObservedAt: time.Now().Add(-RecoveryWindow - time.Second)}) {
		t.Fatal("expected deferred")
	}
}
