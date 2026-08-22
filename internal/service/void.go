package service

import (
	"context"
	"strings"

	"github.com/rr173/task152-sterilecycle/internal/model"
)

func (s *Service) Void(ctx context.Context, batchID, actor, reason string) (model.Batch, error) {
	unlock := s.locks.lock(batchID)
	defer unlock()
	batch, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return model.Batch{}, err
	}
	if batch.Status == model.BatchReleased || batch.Status == model.BatchVoided {
		return model.Batch{}, model.ErrBatchFinal
	}
	if err := model.ValidateReleaseInput(actor); err != nil {
		return model.Batch{}, err
	}
	if strings.TrimSpace(reason) == "" {
		return model.Batch{}, model.FieldError{Field: "reason", Message: "is required"}
	}
	batch.Status = model.BatchVoided
	if err := s.store.UpdateBatch(ctx, batch); err != nil {
		return model.Batch{}, err
	}
	if err := s.store.AddAudit(ctx, batchID, "batch_voided", actor+": "+reason); err != nil {
		return model.Batch{}, err
	}
	return batch, nil
}
