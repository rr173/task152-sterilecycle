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
