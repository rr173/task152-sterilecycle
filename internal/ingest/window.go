package ingest

import (
	"time"

	"sterilecycle/internal/model"
)

const RecoveryWindow = 15 * time.Minute

// IsDeferred reports whether a sample must be treated as a late/back-filled
// sample that cannot participate in conclusions. A sample arriving after the
// batch has reached a frozen state (released or voided) is always deferred,
// regardless of its timestamp: it is a post-release back-fill and must never
// alter the frozen result. Otherwise the recovery-window rule applies.
func IsDeferred(batch model.Batch, sample model.Sample) bool {
	if IsFinal(batch.Status) {
		return true
	}
	if batch.LatestSampleAt.IsZero() {
		return false
	}
	return sample.ObservedAt.Before(batch.LatestSampleAt.Add(-RecoveryWindow))
}

// IsFinal reports whether the batch has reached a state whose conclusions are
// frozen and must not be recomputed. Both a released report and a voided
// batch are terminal: new samples and reviews are rejected or quarantined.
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
