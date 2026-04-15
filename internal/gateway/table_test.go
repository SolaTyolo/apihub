package gateway

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SolaTyolo/apihub/pkg/dsl"
)

func TestTable_ReloadLookup(t *testing.T) {
	tab := NewTable()
	spec := dsl.PipelineSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         "p1",
		Ingress:    dsl.Ingress{Method: "POST", Path: "/rpc/echo"},
		Steps: []dsl.Step{{
			ID: "x", Type: dsl.StepTransform, TransformCEL: "1",
		}},
	}
	tab.Reload([]dsl.PipelineRecord{{
		ID: "p1", Revision: 1, Spec: spec, CreatedAt: time.Now(),
	}}, "/api")
	req := httptest.NewRequest("POST", "/api/rpc/echo", nil)
	got, ok := tab.Lookup(req)
	if !ok || got.ID != "p1" {
		t.Fatalf("lookup ok=%v id=%s", ok, got.ID)
	}
	req2 := httptest.NewRequest("GET", "/api/rpc/echo", nil)
	if _, ok := tab.Lookup(req2); ok {
		t.Fatal("expected miss for wrong method")
	}
}
