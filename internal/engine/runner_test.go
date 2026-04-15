package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SolaTyolo/apihub/internal/connectors"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

func TestRunner_TransformOnly(t *testing.T) {
	rn := &Runner{
		Reg:        connectors.NewRegistry(http.DefaultTransport),
		Connectors: map[string]dsl.ConnectorSpec{},
	}
	p := dsl.PipelineSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         "t1",
		Ingress:    dsl.Ingress{Method: "GET", Path: "/x"},
		Steps: []dsl.Step{
			{
				ID:           "t",
				Type:         dsl.StepTransform,
				TransformCEL: `request.query.q`,
			},
		},
	}
	req := httptest.NewRequest("GET", "/x?q=hi", nil)
	out, status, err := rn.Run(t.Context(), p, req, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != 200 {
		t.Fatalf("status %d", status)
	}
	if out != "hi" {
		t.Fatalf("got %#v", out)
	}
}
