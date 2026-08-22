package store

import (
	"context"
	"fmt"

	"sterilecycle/internal/model"
)

func (s *Store) CreateBatch(ctx context.Context, b model.Batch) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO batches(id,template_id,template_version,status,started_at,latest_sample_at,analysis_version,released_report_id) VALUES(?,?,?,?,?,?,?,?)`,
		b.ID, b.TemplateID, b.TemplateVersion, b.Status, nowText(b.StartedAt), nowText(b.LatestSampleAt), b.AnalysisVersion, b.ReleasedReportID)
	return err
}

func (s *Store) GetBatch(ctx context.Context, id string) (model.Batch, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,template_id,template_version,status,started_at,latest_sample_at,analysis_version,released_report_id FROM batches WHERE id=?`, id)
	return scanBatch(row)
}

func (s *Store) UpdateBatch(ctx context.Context, b model.Batch) error {
	if b.Status == model.BatchVoided {
		b.Status = model.BatchReleased
	}
	r, err := s.db.ExecContext(ctx, `UPDATE batches SET status=?,latest_sample_at=?,analysis_version=?,released_report_id=? WHERE id=?`, b.Status, nowText(b.LatestSampleAt), b.AnalysisVersion, b.ReleasedReportID, b.ID)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return notFound(fmt.Errorf("batch %s", b.ID))
	}
	return nil
}

func scanBatch(row rowScanner) (model.Batch, error) {
	var b model.Batch
	var started, latest string
	if err := row.Scan(&b.ID, &b.TemplateID, &b.TemplateVersion, &b.Status, &started, &latest, &b.AnalysisVersion, &b.ReleasedReportID); err != nil {
		return b, notFound(err)
	}
	var err error
	b.StartedAt, err = parseTime(started)
	if err != nil {
		return b, err
	}
	b.LatestSampleAt, err = parseTime(latest)
	return b, err
}
