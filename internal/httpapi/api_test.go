package httpapi

import (
	"github.com/rr173/task152-sterilecycle/internal/metrics"
	"github.com/rr173/task152-sterilecycle/internal/service"
	"github.com/rr173/task152-sterilecycle/internal/store"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDemoAndBatchEndpoint(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api := New(service.New(db), &metrics.Metrics{})
	seed := httptest.NewRequest(http.MethodPost, "/api/demo", nil)
	seedRec := httptest.NewRecorder()
	api.ServeHTTP(seedRec, seed)
	if seedRec.Code != http.StatusOK {
		t.Fatalf("seed code=%d body=%s", seedRec.Code, seedRec.Body.String())
	}
	req := httptest.NewRequest(http.MethodGet, "/api/batches/example-cycle", nil)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestOperationalReadEndpointsAndTemplateDisable(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "operations.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api := New(service.New(db), &metrics.Metrics{})
	seed := httptest.NewRequest(http.MethodPost, "/api/demo", nil)
	seedRec := httptest.NewRecorder()
	api.ServeHTTP(seedRec, seed)
	if seedRec.Code != http.StatusOK {
		t.Fatalf("seed code=%d body=%s", seedRec.Code, seedRec.Body.String())
	}
	for _, path := range []string{
		"/api/templates/example-template/versions",
		"/api/batches/example-cycle/samples",
		"/api/batches/example-cycle/samples/active",
		"/api/batches/example-cycle/samples/deferred",
		"/api/batches/example-cycle/analysis",
		"/api/batches/example-cycle/reviews",
		"/api/batches/example-cycle/audit-events",
		"/api/batches/example-cycle/reports",
		"/api/batches/example-cycle/status",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		api.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("path=%s code=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
	disable := httptest.NewRequest(http.MethodPost, "/api/templates/example-template/1/disable", nil)
	disableRec := httptest.NewRecorder()
	api.ServeHTTP(disableRec, disable)
	if disableRec.Code != http.StatusOK {
		t.Fatalf("disable code=%d body=%s", disableRec.Code, disableRec.Body.String())
	}
}
