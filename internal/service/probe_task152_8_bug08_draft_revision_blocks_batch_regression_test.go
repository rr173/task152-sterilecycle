package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/model"
	"sterilecycle/internal/store"
)

func TestBug08_DraftRevisionBlocksBatchStart(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "template-version.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := New(db)
	rules := []model.StageRule{{Name: "warm", MinTempC: 90, MaxTempC: 110, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}, {Name: "hold", MinTempC: 120, MaxTempC: 130, MinDurationSeconds: 60, RequiredSensors: []string{"a"}}}
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "enabled", Stages: rules}); err != nil { t.Fatal(err) }
	if _, err = svc.ActivateTemplate(ctx, "t", 1); err != nil { t.Fatal(err) }
	if _, err = svc.CreateTemplate(ctx, model.CreateTemplateRequest{ID: "t", Name: "replacement", Stages: rules}); err != nil { t.Fatal(err) }
	_, err = svc.StartBatch(ctx, model.StartBatchRequest{ID: "blocked", TemplateID: "t", StartedAt: time.Now().Add(-time.Minute)})
	if !errors.Is(err, model.ErrTemplateOff) { t.Fatalf("new draft revision must block batch start, err=%v", err) }
}
