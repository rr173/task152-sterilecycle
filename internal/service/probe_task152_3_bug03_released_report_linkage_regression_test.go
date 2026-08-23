package service_test

import (
	"context"
	"path/filepath"
	"testing"

	"sterilecycle/internal/demo"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
)

func TestBug03_ReleasedReportStaysLinkedToBatch(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "report-link.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	if _, err := demo.Seed(ctx, svc); err != nil {
		t.Fatal(err)
	}
	report, err := svc.Release(ctx, "example-cycle", "quality-operator")
	if err != nil {
		t.Fatal(err)
	}
	status, err := svc.Status(ctx, "example-cycle")
	if err != nil {
		t.Fatal(err)
	}
	if status.ReleasedReport != report.ID {
		t.Fatalf("released_report_id=%q want %q", status.ReleasedReport, report.ID)
	}
	overview, err := svc.Overview(ctx, "example-cycle")
	if err != nil {
		t.Fatal(err)
	}
	if overview.Report == nil || overview.Report.ID != report.ID || overview.Report.BatchID != "example-cycle" {
		t.Fatalf("report linkage was not retained: %+v", overview.Report)
	}
}
