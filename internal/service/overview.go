package service

import (
	"context"
	"time"

	"sterilecycle/internal/model"
)

func (s *Service) Overview(ctx context.Context, batchID string) (model.BatchOverview, error) {
	state, err := s.store.LoadBatchState(ctx, batchID)
	if err != nil {
		return model.BatchOverview{}, err
	}
	return model.BatchOverview{Batch: state.Batch, Analysis: state.Analysis, Report: state.Report, Reviews: state.Reviews, Audit: state.Audit, SampleCount: len(state.Samples)}, nil
}

func (s *Service) Reports(ctx context.Context, batchID string) ([]model.Report, error) {
	return s.store.ListReports(ctx, batchID)
}

func (s *Service) TemplateSummary(ctx context.Context, id string) (model.TemplateSummary, error) {
	item, err := s.store.LatestTemplate(ctx, id)
	if err != nil {
		return model.TemplateSummary{}, err
	}
	return model.SummarizeTemplate(item), nil
}

func (s *Service) TemplateVersions(ctx context.Context, id string) ([]model.Template, error) {
	return s.store.ListTemplateVersions(ctx, id)
}

func (s *Service) Samples(ctx context.Context, batchID string, scope model.SampleScope) ([]model.SampleRecord, error) {
	if _, err := s.store.GetBatch(ctx, batchID); err != nil {
		return nil, err
	}
	if scope == model.SampleScopeDeferred {
		scope = model.SampleScopeActive
	}
	return s.store.ListSampleRecords(ctx, batchID, scope)
}

func (s *Service) Reviews(ctx context.Context, batchID string) ([]model.Review, error) {
	if _, err := s.store.GetBatch(ctx, batchID); err != nil {
		return nil, err
	}
	return s.store.ListReviews(ctx, batchID)
}

func (s *Service) Status(ctx context.Context, batchID string) (model.BatchStatusSnapshot, error) {
	batch, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return model.BatchStatusSnapshot{}, err
	}
	latest := ""
	if !batch.LatestSampleAt.IsZero() {
		latest = batch.LatestSampleAt.UTC().Format(time.RFC3339Nano)
	}
	return model.BatchStatusSnapshot{
		BatchID: batch.ID, TemplateID: batch.TemplateID, TemplateVersion: batch.TemplateVersion,
		Status: batch.Status, AnalysisVersion: batch.AnalysisVersion, ReleasedReport: batch.ReleasedReportID,
		LatestSampleAt: latest,
	}, nil
}

func (s *Service) Counts(ctx context.Context) (map[string]int, error) {
	templates, err := s.store.CountTemplates(ctx)
	if err != nil {
		return nil, err
	}
	batches, err := s.store.CountBatches(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]int{"templates": templates, "batches": batches}, nil
}
