package service

import (
	"context"

	"github.com/rr173/task152-sterilecycle/internal/model"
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
