package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"sterilecycle/internal/analyzer"
	"sterilecycle/internal/ingest"
	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
	"sterilecycle/internal/template"
)

type Service struct {
	store *store.Store
	clock func() time.Time
	locks keyedLocks
}

func New(s *store.Store) *Service      { return &Service{store: s, clock: time.Now} }
func (s *Service) Store() *store.Store { return s.store }

func (s *Service) CreateTemplate(ctx context.Context, req model.CreateTemplateRequest) (model.Template, error) {
	req.Stages = template.NormalizeStages(req.Stages)
	if err := template.ValidateCreate(req); err != nil {
		return model.Template{}, err
	}
	version := 1
	if old, err := s.store.LatestTemplate(ctx, req.ID); err == nil {
		version = old.Version + 1
	}
	t := model.Template{ID: req.ID, Version: version, Name: strings.TrimSpace(req.Name), Status: model.TemplateDraft, Stages: template.CopyRules(req.Stages), CreatedAt: s.clock().UTC()}
	if err := s.store.CreateTemplate(ctx, t); err != nil {
		return model.Template{}, err
	}
	return t, nil
}

func (s *Service) ActivateTemplate(ctx context.Context, id string, version int) (model.Template, error) {
	t, err := s.store.GetTemplate(ctx, id, version)
	if err != nil {
		return t, err
	}
	if err = template.CanActivate(t); err != nil {
		return t, err
	}
	if err = s.store.SetTemplateStatus(ctx, id, version, model.TemplateEnabled); err != nil {
		return t, err
	}
	t.Status = model.TemplateEnabled
	return t, nil
}

func (s *Service) DisableTemplate(ctx context.Context, id string, version int) (model.Template, error) {
	t, err := s.store.GetTemplate(ctx, id, version)
	if err != nil {
		return t, err
	}
	if t.Status == model.TemplateDisabled {
		return t, nil
	}
	if err = s.store.SetTemplateStatus(ctx, id, version, model.TemplateDisabled); err != nil {
		return t, err
	}
	t.Status = model.TemplateDisabled
	return t, nil
}

func (s *Service) Templates(ctx context.Context) ([]model.Template, error) {
	return s.store.ListTemplates(ctx)
}
func (s *Service) Template(ctx context.Context, id string) (model.Template, error) {
	return s.store.LatestTemplate(ctx, id)
}

func (s *Service) StartBatch(ctx context.Context, req model.StartBatchRequest) (model.Batch, error) {
	if err := model.ValidateBatchStart(req, s.clock()); err != nil {
		return model.Batch{}, err
	}
	t, err := s.store.LatestTemplate(ctx, req.TemplateID)
	if err != nil {
		return model.Batch{}, err
	}
	if !template.IsUsable(t) {
		return model.Batch{}, model.ErrTemplateOff
	}
	if req.StartedAt.IsZero() {
		req.StartedAt = s.clock().UTC()
	}
	b := model.Batch{ID: req.ID, TemplateID: t.ID, TemplateVersion: t.Version, Status: model.BatchCollecting, StartedAt: req.StartedAt.UTC()}
	if err := s.store.CreateBatch(ctx, b); err != nil {
		return model.Batch{}, err
	}
	if err := s.store.AddAudit(ctx, b.ID, "batch_started", "template "+t.ID); err != nil {
		return model.Batch{}, err
	}
	return b, nil
}

func (s *Service) AddSamples(ctx context.Context, batchID string, input []model.Sample) ([]model.SampleResult, error) {
	unlock := s.locks.lock(batchID)
	defer unlock()
	batch, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	t, err := s.store.GetTemplate(ctx, batch.TemplateID, batch.TemplateVersion)
	if err != nil {
		return nil, err
	}
	results := make([]model.SampleResult, 0, len(input))
	recalculate := false
	for _, item := range input {
		item.BatchID = batchID
		item, err = ingest.Normalize(item, s.clock())
		if err != nil {
			return nil, err
		}
		if !template.SensorKnown(t, item.SensorID) {
			return nil, model.FieldError{Field: "sensor_id", Message: "is not configured by the selected template"}
		}
		deferred := ingest.IsFinal(batch.Status) || ingest.IsDeferred(batch, item)
		dup, err := s.store.InsertSample(ctx, item, deferred)
		if err != nil {
			return nil, err
		}
		results = append(results, model.SampleResult{Sample: item, Duplicate: dup, Deferred: deferred})
		if !dup && !deferred {
			recalculate = true
			if item.ObservedAt.After(batch.LatestSampleAt) {
				batch.LatestSampleAt = item.ObservedAt
			}
		}
		if deferred && !dup {
			if err := s.store.AddAudit(ctx, batchID, "sample_deferred", "late or final-batch sample from "+item.SensorID); err != nil {
				return nil, err
			}
		}
	}
	if recalculate {
		if err := s.store.UpdateBatch(ctx, batch); err != nil {
			return nil, err
		}
		if _, err := s.recalculateLocked(ctx, batch); err != nil {
			return nil, err
		}
	}
	return results, nil
}

func (s *Service) Recalculate(ctx context.Context, batchID string) (model.Analysis, error) {
	unlock := s.locks.lock(batchID)
	defer unlock()
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return model.Analysis{}, err
	}
	return s.recalculateLocked(ctx, b)
}

func (s *Service) recalculateLocked(ctx context.Context, batch model.Batch) (model.Analysis, error) {
	if ingest.IsFinal(batch.Status) {
		return model.Analysis{}, model.ErrBatchFinal
	}
	t, err := s.store.GetTemplate(ctx, batch.TemplateID, batch.TemplateVersion)
	if err != nil {
		return model.Analysis{}, err
	}
	samples, err := s.store.ListSamples(ctx, batch.ID, false)
	if err != nil {
		return model.Analysis{}, err
	}
	reviews, err := s.store.ListReviews(ctx, batch.ID)
	if err != nil {
		return model.Analysis{}, err
	}
	analysis := analyzer.Evaluate(t, samples, analyzer.IgnoredSensors(reviews), batch.AnalysisVersion+1, s.clock())
	analysis.BatchID = batch.ID
	if err = s.store.SaveAnalysis(ctx, analysis); err != nil {
		return model.Analysis{}, err
	}
	batch.Status = analysis.Status
	batch.AnalysisVersion = analysis.Version
	if err = s.store.UpdateBatch(ctx, batch); err != nil {
		return model.Analysis{}, err
	}
	if err = s.store.AddAudit(ctx, batch.ID, "analysis_saved", analyzer.Summary(analysis)); err != nil {
		return model.Analysis{}, err
	}
	return analysis, nil
}

func (s *Service) AddReview(ctx context.Context, batchID, sensor, reason, actor string) (model.Review, model.Analysis, error) {
	unlock := s.locks.lock(batchID)
	defer unlock()
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return model.Review{}, model.Analysis{}, err
	}
	if ingest.IsFinal(b.Status) {
		return model.Review{}, model.Analysis{}, model.ErrBatchFinal
	}
	t, err := s.store.GetTemplate(ctx, b.TemplateID, b.TemplateVersion)
	if err != nil {
		return model.Review{}, model.Analysis{}, err
	}
	if !template.SensorKnown(t, sensor) {
		return model.Review{}, model.Analysis{}, model.FieldError{Field: "sensor_id", Message: "is unknown"}
	}
	if err := model.ValidateReviewInput(sensor, reason, actor); err != nil {
		return model.Review{}, model.Analysis{}, err
	}
	r := model.Review{ID: newID("review"), BatchID: batchID, SensorID: sensor, Reason: reason, Actor: actor, Status: model.ReviewConfirmed, CreatedAt: s.clock().UTC()}
	if err = s.store.CreateReview(ctx, r); err != nil {
		return model.Review{}, model.Analysis{}, err
	}
	if err = s.store.AddAudit(ctx, batchID, "review_confirmed", sensor+": "+reason); err != nil {
		return model.Review{}, model.Analysis{}, err
	}
	// A confirmed review changes which sensors the analyzer considers, so a fresh
	// analysis version must be generated and persisted immediately; otherwise the
	// batch keeps returning the stale pre-review analysis and the review is untraceable.
	analysis, err := s.recalculateLocked(ctx, b)
	if err != nil {
		return r, model.Analysis{}, err
	}
	return r, analysis, nil
}

func (s *Service) Release(ctx context.Context, batchID, actor string) (model.Report, error) {
	unlock := s.locks.lock(batchID)
	defer unlock()
	b, err := s.store.GetBatch(ctx, batchID)
	if err != nil {
		return model.Report{}, err
	}
	if b.Status != model.BatchReleasable {
		return model.Report{}, model.ErrConflict
	}
	if err := model.ValidateReleaseInput(actor); err != nil {
		return model.Report{}, err
	}
	analysis, err := s.store.LatestAnalysis(ctx, batchID)
	if err != nil {
		return model.Report{}, err
	}
	r := model.Report{ID: newID("report"), BatchID: batchID, AnalysisVersion: analysis.Version, Status: model.BatchReleased, TemplateVersion: b.TemplateVersion, Summary: analyzer.Summary(analysis), CreatedAt: s.clock().UTC()}
	if err = s.store.CreateReport(ctx, r); err != nil {
		return model.Report{}, err
	}
	b.Status = model.BatchReleased
	b.ReleasedReportID = r.ID
	if err = s.store.UpdateBatch(ctx, b); err != nil {
		return model.Report{}, err
	}
	if err = s.store.AddAudit(ctx, batchID, "batch_released", "released by "+actor); err != nil {
		return model.Report{}, err
	}
	return r, nil
}

func (s *Service) Batch(ctx context.Context, id string) (model.Batch, error) {
	return s.store.GetBatch(ctx, id)
}
func (s *Service) Analysis(ctx context.Context, id string) (model.Analysis, error) {
	return s.store.LatestAnalysis(ctx, id)
}
func (s *Service) Audit(ctx context.Context, id string) ([]model.AuditEvent, error) {
	return s.store.ListAudit(ctx, id)
}

func newID(prefix string) string {
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(bytes[:])
}
