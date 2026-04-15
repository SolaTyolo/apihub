package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/SolaTyolo/apihub/internal/app"
	"github.com/SolaTyolo/apihub/internal/connectors"
	"github.com/SolaTyolo/apihub/internal/openapi"
	"github.com/SolaTyolo/apihub/internal/storage"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

type Handlers struct {
	Hub      *app.Hub
	Registry *connectors.Registry
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

func (h *Handlers) ListConnectors(w http.ResponseWriter, r *http.Request) {
	items, err := h.Hub.Store.ListConnectors(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) PostConnector(w http.ResponseWriter, r *http.Request) {
	var spec dsl.ConnectorSpec
	if !readJSON(w, r, &spec) {
		return
	}
	if err := dsl.ValidateConnector(spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rec, err := h.Hub.Store.UpsertConnector(r.Context(), spec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = h.Hub.Reload(r.Context())
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handlers) PutConnector(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var spec dsl.ConnectorSpec
	if !readJSON(w, r, &spec) {
		return
	}
	spec.ID = id
	if err := dsl.ValidateConnector(spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rec, err := h.Hub.Store.UpsertConnector(r.Context(), spec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = h.Hub.Reload(r.Context())
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handlers) GetConnector(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rec, err := h.Hub.Store.GetConnector(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if rec == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handlers) DeleteConnector(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.Hub.Store.DeleteConnector(r.Context(), id); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = h.Hub.Reload(r.Context())
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ConnectorHealth(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rec, err := h.Hub.Store.GetConnector(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if rec == nil {
		http.NotFound(w, r)
		return
	}
	if err := h.Registry.Ping(r.Context(), rec.Spec); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) ListPipelines(w http.ResponseWriter, r *http.Request) {
	items, err := h.Hub.Store.ListPipelineHeads(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) CreatePipeline(w http.ResponseWriter, r *http.Request) {
	var spec dsl.PipelineSpec
	if !readJSON(w, r, &spec) {
		return
	}
	if err := dsl.ValidatePipeline(spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rec, err := h.Hub.Store.CreatePipelineRevision(r.Context(), spec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = h.Hub.Reload(r.Context())
	writeJSON(w, http.StatusCreated, rec)
}

func (h *Handlers) UpdatePipeline(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var spec dsl.PipelineSpec
	if !readJSON(w, r, &spec) {
		return
	}
	if spec.ID != "" && spec.ID != id {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body id must match path id"})
		return
	}
	spec.ID = id
	if err := dsl.ValidatePipeline(spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rec, err := h.Hub.Store.CreatePipelineRevision(r.Context(), spec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = h.Hub.Reload(r.Context())
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handlers) GetPipeline(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	revStr := r.URL.Query().Get("revision")
	var rev int64
	if revStr != "" {
		v, err := strconv.ParseInt(revStr, 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid revision"})
			return
		}
		rev = v
	}
	rec, err := h.Hub.Store.GetPipeline(r.Context(), id, rev)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if rec == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handlers) ListPipelineRevisions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	items, err := h.Hub.Store.ListPipelineRevisions(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) ImportOpenAPI(w http.ResponseWriter, r *http.Request) {
	var req dsl.OpenAPIImportRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.RawJSON == "" || req.ConnectorID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "connectorId and rawJson are required"})
		return
	}
	doc, err := openapi.Parse([]byte(req.RawJSON))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	connSpec, err := openapi.BuildConnector(doc, req.ConnectorID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := dsl.ValidateConnector(connSpec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, err := h.Hub.Store.UpsertConnector(r.Context(), connSpec); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	result := dsl.OpenAPIImportResult{
		ConnectorID: connSpec.ID,
		BaseURL:     connSpec.BaseURL,
	}
	if req.GeneratePlaceholderPipelines {
		pipes, err := openapi.PlaceholderPipelines(doc, req.ConnectorID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		for _, p := range pipes {
			if err := dsl.ValidatePipeline(p); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if _, err := h.Hub.Store.CreatePipelineRevision(r.Context(), p); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			result.PipelineIDs = append(result.PipelineIDs, p.ID)
		}
		result.Operations = len(result.PipelineIDs)
	} else {
		// count operations without persisting pipelines
		pipes, _ := openapi.PlaceholderPipelines(doc, req.ConnectorID)
		result.Operations = len(pipes)
	}
	_ = h.Hub.Reload(r.Context())
	writeJSON(w, http.StatusOK, result)
}
