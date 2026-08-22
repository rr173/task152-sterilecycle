package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

func (s *Store) SaveAnalysis(ctx context.Context, analysis model.Analysis) error {
	payload, err := json.Marshal(analysis)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO analyses(batch_id,version,status,payload_json,created_at) VALUES(?,?,?,?,?)`, analysis.BatchID, analysis.Version, analysis.Status, string(payload), nowText(analysis.CreatedAt))
	return err
}

func (s *Store) LatestAnalysis(ctx context.Context, batchID string) (model.Analysis, error) {
	var raw string
	row := s.db.QueryRowContext(ctx, `SELECT payload_json FROM analyses WHERE batch_id=? ORDER BY version DESC LIMIT 1`, batchID)
	if err := row.Scan(&raw); err != nil {
		return model.Analysis{}, notFound(err)
	}
	var analysis model.Analysis
	if err := json.Unmarshal([]byte(raw), &analysis); err != nil {
		return analysis, err
	}
	return analysis, nil
}

func (s *Store) CreateReview(ctx context.Context, review model.Review) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO reviews(id,batch_id,sensor_id,reason,actor,status,created_at) VALUES(?,?,?,?,?,?,?)`, review.ID, review.BatchID, review.SensorID, review.Reason, review.Actor, review.Status, nowText(review.CreatedAt))
	return err
}

func (s *Store) ListReviews(ctx context.Context, batchID string) ([]model.Review, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,batch_id,sensor_id,reason,actor,status,created_at FROM reviews WHERE batch_id=? ORDER BY created_at`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Review
	for rows.Next() {
		var item model.Review
		var created string
		if err := rows.Scan(&item.ID, &item.BatchID, &item.SensorID, &item.Reason, &item.Actor, &item.Status, &created); err != nil {
			return nil, err
		}
		item.CreatedAt, err = parseTime(created)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) CreateReport(ctx context.Context, report model.Report) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO reports(id,batch_id,analysis_version,status,template_version,summary,created_at) VALUES(?,?,?,?,?,?,?)`, report.ID, report.BatchID, report.AnalysisVersion, report.Status, report.TemplateVersion, report.Summary, nowText(report.CreatedAt))
	return err
}

func (s *Store) AddAudit(ctx context.Context, batchID, action, detail string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO audit_events(batch_id,action,detail,created_at) VALUES(?,?,?,CURRENT_TIMESTAMP)`, batchID, action, detail)
	return err
}

func (s *Store) ListAudit(ctx context.Context, batchID string) ([]model.AuditEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,batch_id,action,detail,created_at FROM audit_events WHERE batch_id=? ORDER BY id`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.AuditEvent
	for rows.Next() {
		var a model.AuditEvent
		var created string
		if err := rows.Scan(&a.ID, &a.BatchID, &a.Action, &a.Detail, &created); err != nil {
			return nil, err
		}
		a.CreatedAt, err = parseTime(created)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Report(ctx context.Context, id string) (model.Report, error) {
	var r model.Report
	var created string
	err := s.db.QueryRowContext(ctx, `SELECT id,batch_id,analysis_version,status,template_version,summary,created_at FROM reports WHERE id=?`, id).Scan(&r.ID, &r.BatchID, &r.AnalysisVersion, &r.Status, &r.TemplateVersion, &r.Summary, &created)
	if err != nil {
		return r, notFound(err)
	}
	r.CreatedAt, err = parseTime(created)
	return r, err
}

func (s *Store) AssertHealthy(ctx context.Context) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='batches'`).Scan(&n); err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("schema is incomplete")
	}
	return nil
}
