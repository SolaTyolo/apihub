package gateway

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SolaTyolo/apihub/internal/engine"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// PipelineDeps bundles runtime dependencies for executing pipelines.
type PipelineDeps struct {
	Runner *engine.Runner
	Table  *Table
}

// Handler returns an HTTP handler that dispatches to the orchestration engine.
func Handler(deps PipelineDeps) http.Handler {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		spec, ok := deps.Table.Lookup(r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		var body any
		if r.Body != nil {
			defer r.Body.Close()
			if r.ContentLength != 0 || r.Header.Get("Content-Type") != "" {
				limited := io.LimitReader(r.Body, 8<<20)
				b, err := io.ReadAll(limited)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if len(b) > 0 {
					if err := json.Unmarshal(b, &body); err != nil {
						body = string(b)
					}
				}
			}
		}
		out, status, err := deps.Runner.Run(r.Context(), spec, r, body)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(out)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(out)
	})
	return otelhttp.NewHandler(h, "pipeline")
}
