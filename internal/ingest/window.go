package ingest

import (
	"time"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

const RecoveryWindow = 15 * time.Minute

func IsDeferred(batch model.Batch, sample model.Sample) bool {
	if batch.LatestSampleAt.IsZero() {
		return false
	}
	return sample.ObservedAt.Before(batch.LatestSampleAt.Add(-RecoveryWindow))
}

func IsFinal(status model.BatchStatus) bool {
	return status == model.BatchReleased || status == model.BatchVoided
}

func SortSamples(samples []model.Sample) {
	for i := 1; i < len(samples); i++ {
		for j := i; j > 0 && samples[j].ObservedAt.Before(samples[j-1].ObservedAt); j-- {
			samples[j], samples[j-1] = samples[j-1], samples[j]
		}
	}
}
