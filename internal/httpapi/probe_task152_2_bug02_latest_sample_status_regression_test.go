package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"sterilecycle/internal/metrics"
	"sterilecycle/internal/model"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
)

func TestBug02_StatusReportsLatestAcceptedSample(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api := New(service.New(db), &metrics.Metrics{})
	seed := httptest.NewRecorder()
	api.ServeHTTP(seed, httptest.NewRequest(http.MethodPost, "/api/demo", nil))
	if seed.Code != http.StatusOK {
		t.Fatalf("seed status=%d", seed.Code)
	}
	read := httptest.NewRecorder()
	api.ServeHTTP(read, httptest.NewRequest(http.MethodGet, "/api/batches/example-cycle/status", nil))
	if read.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", read.Code, read.Body.String())
	}
	var snapshot model.BatchStatusSnapshot
	if err := json.NewDecoder(read.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.LatestSampleAt == "" {
		t.Fatalf("status did not expose the latest accepted sample: %+v", snapshot)
	}
}
