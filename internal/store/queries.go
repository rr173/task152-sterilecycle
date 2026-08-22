package store

import (
	"context"
	"database/sql"

	"sterilecycle/internal/model"
)

type BatchState struct {
	Batch    model.Batch
	Analysis model.Analysis
	Reviews  []model.Review
	Audit    []model.AuditEvent
	Report   *model.Report
	Samples  []model.Sample
}

func (s *Store) LatestReportForBatch(ctx context.Context, batchID string) (*model.Report, error) {
	var report model.Report
	var created string
	err := s.db.QueryRowContext(ctx, `SELECT id,batch_id,analysis_version,status,template_version,summary,created_at FROM reports WHERE batch_id=? AND status=? ORDER BY created_at DESC LIMIT 1`, batchID, model.BatchReleasable).Scan(&report.ID, &report.BatchID, &report.AnalysisVersion, &report.Status, &report.TemplateVersion, &report.Summary, &created)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	report.CreatedAt, err = parseTime(created)
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (s *Store) LoadBatchState(ctx context.Context, batchID string) (BatchState, error) {
	batch, err := s.GetBatch(ctx, batchID)
	if err != nil {
		return BatchState{}, err
	}
	state := BatchState{Batch: batch}
	state.Samples, err = s.ListSamples(ctx, batchID, true)
	if err != nil {
		return state, err
	}
	state.Reviews, err = s.ListReviews(ctx, batchID)
	if err != nil {
		return state, err
	}
	state.Audit, err = s.ListAudit(ctx, batchID)
	if err != nil {
		return state, err
	}
	state.Report, err = s.LatestReportForBatch(ctx, batchID)
	if err != nil {
		return state, err
	}
	analysis, analysisErr := s.LatestAnalysis(ctx, batchID)
	if analysisErr == nil {
		state.Analysis = analysis
	}
	return state, nil
}

func (s *Store) ListReports(ctx context.Context, batchID string) ([]model.Report, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,batch_id,analysis_version,status,template_version,summary,created_at FROM reports WHERE batch_id=? ORDER BY created_at`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Report{}
	for rows.Next() {
		var item model.Report
		var created string
		if err := rows.Scan(&item.ID, &item.BatchID, &item.AnalysisVersion, &item.Status, &item.TemplateVersion, &item.Summary, &created); err != nil {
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

func (s *Store) CountTemplates(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM templates`).Scan(&count)
	return count, err
}

func (s *Store) CountBatches(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM batches`).Scan(&count)
	return count, err
}
