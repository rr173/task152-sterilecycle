package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"sterilecycle/internal/metrics"
	"sterilecycle/internal/model"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
)

func TestBug01_DeferredSamplesRemainAuditable(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "deferred.db"))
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
	releaseBody := bytes.NewBufferString(`{"actor":"auditor"}`)
	release := httptest.NewRecorder()
	api.ServeHTTP(release, httptest.NewRequest(http.MethodPost, "/api/batches/example-cycle/release", releaseBody))
	if release.Code != http.StatusCreated {
		t.Fatalf("release status=%d body=%s", release.Code, release.Body.String())
	}
	sampleBody := bytes.NewBufferString(`[{"sensor_id":"chamber-a","sequence":999,"observed_at":"` + time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano) + `","temperature_c":70,"pressure_kpa":220,"valve_state":"closed","unit":"C"}]`)
	write := httptest.NewRecorder()
	api.ServeHTTP(write, httptest.NewRequest(http.MethodPost, "/api/batches/example-cycle/samples", sampleBody))
	if write.Code != http.StatusOK {
		t.Fatalf("sample status=%d body=%s", write.Code, write.Body.String())
	}
	read := httptest.NewRecorder()
	api.ServeHTTP(read, httptest.NewRequest(http.MethodGet, "/api/batches/example-cycle/samples/deferred", nil))
	if read.Code != http.StatusOK {
		t.Fatalf("deferred status=%d body=%s", read.Code, read.Body.String())
	}
	var records []model.SampleRecord
	if err := json.NewDecoder(read.Body).Decode(&records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || !records[0].Deferred {
		t.Fatalf("deferred records=%+v", records)
	}
}
