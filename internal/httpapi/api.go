package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/rr173/task152-sterilecycle/internal/demo"
	"github.com/rr173/task152-sterilecycle/internal/metrics"
	"github.com/rr173/task152-sterilecycle/internal/model"
	"github.com/rr173/task152-sterilecycle/internal/service"
	"github.com/rr173/task152-sterilecycle/internal/webui"
)

type API struct {
	svc     *service.Service
	metrics *metrics.Metrics
	mux     *http.ServeMux
}

func New(svc *service.Service, metric *metrics.Metrics) *API {
	a := &API{svc: svc, metrics: metric, mux: http.NewServeMux()}
	a.routes()
	return a
}
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.metrics.Request()
	a.mux.ServeHTTP(w, r)
}

func (a *API) routes() {
	a.mux.Handle("/", webui.Handler())
	a.mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	a.mux.HandleFunc("/readyz", a.ready)
	a.mux.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, a.metrics.Snapshot()) })
	a.mux.HandleFunc("/api/stats", a.stats)
	a.mux.HandleFunc("/api/templates", a.templates)
	a.mux.HandleFunc("/api/templates/", a.templateAction)
	a.mux.HandleFunc("/api/batches", a.batches)
	a.mux.HandleFunc("/api/batches/", a.batchAction)
	a.mux.HandleFunc("/api/demo", a.seedDemo)
	a.mux.HandleFunc("GET /api/templates/{id}/versions", a.templateVersions)
	a.mux.HandleFunc("POST /api/templates/{id}/{version}/disable", a.disableTemplate)
	a.mux.HandleFunc("GET /api/batches/{id}/samples", a.batchSamples)
	a.mux.HandleFunc("GET /api/batches/{id}/samples/active", a.activeSamples)
	a.mux.HandleFunc("GET /api/batches/{id}/samples/deferred", a.deferredSamples)
	a.mux.HandleFunc("GET /api/batches/{id}/analysis", a.batchAnalysis)
	a.mux.HandleFunc("GET /api/batches/{id}/reviews", a.batchReviews)
	a.mux.HandleFunc("GET /api/batches/{id}/audit-events", a.batchAudit)
	a.mux.HandleFunc("GET /api/batches/{id}/reports", a.batchReports)
	a.mux.HandleFunc("GET /api/batches/{id}/status", a.batchStatus)
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Recover(r.Context()); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (a *API) templates(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := a.svc.Templates(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var req model.CreateTemplateRequest
		if err := decode(r, &req); err != nil {
			writeError(w, err)
			return
		}
		item, err := a.svc.CreateTemplate(r.Context(), req)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func (a *API) templateAction(w http.ResponseWriter, r *http.Request) {
	parts := split(r.URL.Path, "/api/templates/")
	if len(parts) == 2 && parts[1] == "summary" && r.Method == http.MethodGet {
		item, err := a.svc.TemplateSummary(r.Context(), parts[0])
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) != 3 || parts[2] != "activate" || r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	version, err := strconv.Atoi(parts[1])
	if err != nil {
		writeError(w, model.FieldError{Field: "template", Message: "path must contain id and version"})
		return
	}
	item, err := a.svc.ActivateTemplate(r.Context(), parts[0], version)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) templateVersions(w http.ResponseWriter, r *http.Request) {
	items, err := a.svc.TemplateVersions(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) disableTemplate(w http.ResponseWriter, r *http.Request) {
	version, err := strconv.Atoi(r.PathValue("version"))
	if err != nil {
		writeError(w, model.FieldError{Field: "version", Message: "must be an integer"})
		return
	}
	item, err := a.svc.DisableTemplate(r.Context(), r.PathValue("id"), version)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (a *API) batches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req model.StartBatchRequest
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	item, err := a.svc.StartBatch(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
func (a *API) batchAction(w http.ResponseWriter, r *http.Request) {
	parts := split(r.URL.Path, "/api/batches/")
	if len(parts) < 1 {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id := parts[0]
	if len(parts) == 1 && r.Method == http.MethodGet {
		a.batchDetail(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "samples" && r.Method == http.MethodPost {
		a.samples(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "reviews" && r.Method == http.MethodPost {
		a.review(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "release" && r.Method == http.MethodPost {
		a.release(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "void" && r.Method == http.MethodPost {
		a.void(w, r, id)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}
func (a *API) batchDetail(w http.ResponseWriter, r *http.Request, id string) {
	overview, err := a.svc.Overview(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}

func (a *API) batchSamples(w http.ResponseWriter, r *http.Request) {
	a.writeSamples(w, r, model.SampleScopeAll)
}

func (a *API) activeSamples(w http.ResponseWriter, r *http.Request) {
	a.writeSamples(w, r, model.SampleScopeActive)
}

func (a *API) deferredSamples(w http.ResponseWriter, r *http.Request) {
	a.writeSamples(w, r, model.SampleScopeDeferred)
}

func (a *API) writeSamples(w http.ResponseWriter, r *http.Request, scope model.SampleScope) {
	items, err := a.svc.Samples(r.Context(), r.PathValue("id"), scope)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) batchAnalysis(w http.ResponseWriter, r *http.Request) {
	item, err := a.svc.Analysis(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) batchReviews(w http.ResponseWriter, r *http.Request) {
	items, err := a.svc.Reviews(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) batchAudit(w http.ResponseWriter, r *http.Request) {
	items, err := a.svc.Audit(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) batchReports(w http.ResponseWriter, r *http.Request) {
	items, err := a.svc.Reports(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) batchStatus(w http.ResponseWriter, r *http.Request) {
	item, err := a.svc.Status(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	data, err := a.svc.Counts(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}
func (a *API) samples(w http.ResponseWriter, r *http.Request, id string) {
	var input []model.Sample
	if err := decode(r, &input); err != nil {
		writeError(w, err)
		return
	}
	items, err := a.svc.AddSamples(r.Context(), id, input)
	if err != nil {
		writeError(w, err)
		return
	}
	a.metrics.SampleWrite()
	a.metrics.Analysis()
	writeJSON(w, http.StatusOK, items)
}
func (a *API) review(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		SensorID string `json:"sensor_id"`
		Reason   string `json:"reason"`
		Actor    string `json:"actor"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	item, analysis, err := a.svc.AddReview(r.Context(), id, req.SensorID, req.Reason, req.Actor)
	if err != nil {
		writeError(w, err)
		return
	}
	a.metrics.Analysis()
	writeJSON(w, http.StatusCreated, map[string]any{"review": item, "analysis": analysis})
}
func (a *API) release(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ReleaseRequest
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	item, err := a.svc.Release(r.Context(), id, req.Actor)
	if err != nil {
		writeError(w, err)
		return
	}
	a.metrics.Release()
	writeJSON(w, http.StatusCreated, item)
}

func (a *API) void(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		Actor  string `json:"actor"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	batch, err := a.svc.Void(r.Context(), id, req.Actor, req.Reason)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, batch)
}
func (a *API) seedDemo(w http.ResponseWriter, r *http.Request) {
	result, err := demo.Seed(r.Context(), a.svc)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func decode(r *http.Request, out any) error {
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var field model.FieldError
	if errors.As(err, &field) || errors.Is(err, model.ErrValidation) {
		status = http.StatusBadRequest
	}
	if errors.Is(err, model.ErrConflict) || errors.Is(err, model.ErrBatchFinal) || errors.Is(err, model.ErrTemplateOff) {
		status = http.StatusConflict
	}
	if strings.Contains(err.Error(), "not found") {
		status = http.StatusNotFound
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
