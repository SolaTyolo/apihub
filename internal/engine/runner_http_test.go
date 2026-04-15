package engine

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SolaTyolo/apihub/internal/connectors"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

func TestRunner_HTTPCall(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": r.URL.Path})
	}))
	t.Cleanup(up.Close)

	rn := &Runner{
		Reg: connectors.NewRegistry(http.DefaultTransport),
		Connectors: map[string]dsl.ConnectorSpec{
			"u": {
				DSLVersion: dsl.CurrentDSLVersion,
				ID:         "u",
				BaseURL:    up.URL,
			},
		},
	}
	p := dsl.PipelineSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         "p",
		Ingress:    dsl.Ingress{Method: "GET", Path: "/x"},
		Steps: []dsl.Step{{
			ID: "c", Type: dsl.StepHTTPCall, ConnectorID: "u", Method: "GET", Path: "/api",
		}},
	}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	out, status, err := rn.Run(t.Context(), p, req, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("out type %T", out)
	}
	body, ok := m["body"].(map[string]any)
	if !ok || body["ok"] != true {
		t.Fatalf("out %#v", out)
	}
}
