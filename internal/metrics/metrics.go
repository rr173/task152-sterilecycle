package metrics

import "sync/atomic"

type Snapshot struct {
	Requests     uint64 `json:"requests"`
	SampleWrites uint64 `json:"sample_writes"`
	Analyses     uint64 `json:"analyses"`
	Releases     uint64 `json:"releases"`
}
type Metrics struct {
	requests     atomic.Uint64
	sampleWrites atomic.Uint64
	analyses     atomic.Uint64
	releases     atomic.Uint64
}

func (m *Metrics) Request()     { m.requests.Add(1) }
func (m *Metrics) SampleWrite() { m.sampleWrites.Add(1) }
func (m *Metrics) Analysis()    { m.analyses.Add(1) }
func (m *Metrics) Release()     { m.releases.Add(1) }
func (m *Metrics) Snapshot() Snapshot {
	return Snapshot{m.requests.Load(), m.sampleWrites.Load(), m.analyses.Load(), m.releases.Load()}
}
