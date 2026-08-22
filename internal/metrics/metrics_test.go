package metrics

import "testing"

func TestSnapshot(t *testing.T) {
	var m Metrics
	m.Request()
	m.SampleWrite()
	m.Analysis()
	m.Release()
	s := m.Snapshot()
	if s.Requests != 1 || s.SampleWrites != 1 || s.Analyses != 1 || s.Releases != 1 {
		t.Fatalf("snapshot=%+v", s)
	}
}
