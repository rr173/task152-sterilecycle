package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
)

func TestStartBatchBlockedWhenLatestTemplateNotEnabled(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "draft.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 120, RequiredSensors: []string{"a"}}}

	// v1 exists and is enabled, so batches can start against it.
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b1", TemplateID: "t", StartedAt: time.Now().Add(-5 * time.Minute)}); err != nil {
		t.Fatalf("start against enabled v1: %v", err)
	}

	// A new draft version is created but never enabled.
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "T v2", Stages: rules}); err != nil {
		t.Fatal(err)
	}
	latest, err := svc.Template(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	if latest.Version != 2 || latest.Status != model.TemplateDraft {
		t.Fatalf("expected latest draft v2, got v%d %s", latest.Version, latest.Status)
	}

	// Starting a fresh batch must be blocked: the latest version is not enabled.
	if _, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "b2", TemplateID: "t", StartedAt: time.Now().Add(-5 * time.Minute)}); err != model.ErrTemplateOff {
		t.Fatalf("expected ErrTemplateOff when latest is a draft, got %v", err)
	}
}
