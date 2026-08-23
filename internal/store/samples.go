package store

import (
	"context"
	"database/sql"
	"time"

	"sterilecycle/internal/model"
)

func (s *Store) InsertSample(ctx context.Context, sample model.Sample, deferred bool) (bool, error) {
	var existing model.Sample
	var oldDeferred int
	var observed string
	err := s.db.QueryRowContext(ctx, `SELECT batch_id,sensor_id,sequence,observed_at,temperature_c,pressure_kpa,valve_state,unit,deferred FROM samples WHERE batch_id=? AND sensor_id=? AND sequence=?`, sample.BatchID, sample.SensorID, sample.Sequence).
		Scan(&existing.BatchID, &existing.SensorID, &existing.Sequence, &observed, &existing.Temperature, &existing.PressureKPa, &existing.ValveState, &existing.Unit, &oldDeferred)
	if err == nil {
		existing.ObservedAt, _ = parseTime(observed)
		if existing.ObservedAt.Equal(sample.ObservedAt) && existing.Temperature == sample.Temperature && existing.PressureKPa == sample.PressureKPa && existing.ValveState == sample.ValveState && existing.Unit == sample.Unit && (oldDeferred != 0) == deferred {
			return true, nil
		}
		return false, model.ErrConflict
	}
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO samples(batch_id,sensor_id,sequence,observed_at,temperature_c,pressure_kpa,valve_state,unit,deferred) VALUES(?,?,?,?,?,?,?,?,?)`, sample.BatchID, sample.SensorID, sample.Sequence, nowText(sample.ObservedAt), sample.Temperature, sample.PressureKPa, sample.ValveState, sample.Unit, boolInt(deferred))
	return false, err
}

func (s *Store) ListSamples(ctx context.Context, batchID string, includeDeferred bool) ([]model.Sample, error) {
	query := `SELECT batch_id,sensor_id,sequence,observed_at,temperature_c,pressure_kpa,valve_state,unit FROM samples WHERE batch_id=?`
	if !includeDeferred {
		query += ` AND deferred=0`
	}
	query += ` ORDER BY observed_at,sensor_id,sequence`
	rows, err := s.db.QueryContext(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Sample
	for rows.Next() {
		var sample model.Sample
		var observed string
		if err := rows.Scan(&sample.BatchID, &sample.SensorID, &sample.Sequence, &observed, &sample.Temperature, &sample.PressureKPa, &sample.ValveState, &sample.Unit); err != nil {
			return nil, err
		}
		sample.ObservedAt, err = parseTime(observed)
		if err != nil {
			return nil, err
		}
		out = append(out, sample)
	}
	return out, rows.Err()
}

func (s *Store) ListSampleRecords(ctx context.Context, batchID string, scope model.SampleScope) ([]model.SampleRecord, error) {
	query := `SELECT batch_id,sensor_id,sequence,observed_at,temperature_c,pressure_kpa,valve_state,unit,deferred FROM samples WHERE batch_id=?`
	switch scope {
	case model.SampleScopeAll:
	case model.SampleScopeActive:
		query += ` AND deferred=0`
	case model.SampleScopeDeferred:
		query += ` AND deferred=1`
	default:
		return nil, model.FieldError{Field: "sample_scope", Message: "is invalid"}
	}
	query += ` ORDER BY observed_at,sensor_id,sequence`
	rows, err := s.db.QueryContext(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.SampleRecord{}
	for rows.Next() {
		var item model.SampleRecord
		var observed string
		var deferred int
		if err := rows.Scan(&item.BatchID, &item.SensorID, &item.Sequence, &observed, &item.Temperature, &item.PressureKPa, &item.ValveState, &item.Unit, &deferred); err != nil {
			return nil, err
		}
		item.ObservedAt, err = parseTime(observed)
		if err != nil {
			return nil, err
		}
		item.Deferred = deferred != 0
		out = append(out, item)
	}
	return out, rows.Err()
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *Store) SampleCount(ctx context.Context, batchID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM samples WHERE batch_id=?`, batchID).Scan(&n)
	return n, err
}

// LatestAcceptedSampleAt returns the RFC3339 timestamp of the most recently
// observed accepted (non-deferred) sample for the batch. Accepted samples are
// those admitted into the cycle; deferred audit samples (deferred=1) are
// excluded so they cannot masquerade as live collection progress. An empty
// string means no accepted sample has been recorded yet.
func (s *Store) LatestAcceptedSampleAt(ctx context.Context, batchID string) string {
	rows, err := s.db.QueryContext(ctx, `SELECT observed_at FROM samples WHERE batch_id=? AND deferred=0`, batchID)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var latest time.Time
	found := false
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return ""
		}
		observed, err := parseTime(raw)
		if err != nil {
			return ""
		}
		if !found || observed.After(latest) {
			latest = observed
			found = true
		}
	}
	if !found {
		return ""
	}
	return nowText(latest)
}
