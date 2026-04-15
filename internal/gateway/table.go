package gateway

import (
	"net/http"
	"strings"
	"sync"

	"github.com/SolaTyolo/apihub/pkg/dsl"
)

// Table maps effective ingress (method+path) to latest pipeline spec.
type Table struct {
	mu    sync.RWMutex
	index map[string]dsl.PipelineSpec
}

func NewTable() *Table {
	return &Table{index: map[string]dsl.PipelineSpec{}}
}

func effectiveIngress(base string, in dsl.Ingress) dsl.Ingress {
	b := strings.TrimSuffix(strings.TrimSpace(base), "/")
	p := strings.TrimSpace(in.Path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if b == "" {
		return dsl.Ingress{Method: in.Method, Path: p}
	}
	return dsl.Ingress{Method: in.Method, Path: b + p}
}

// Reload replaces the routing table from latest pipeline revisions.
func (t *Table) Reload(records []dsl.PipelineRecord, publicBase string) {
	next := make(map[string]dsl.PipelineSpec, len(records))
	for _, rec := range records {
		eff := effectiveIngress(publicBase, rec.Spec.Ingress)
		key := dsl.IngressRouteKey(eff.Method, eff.Path)
		next[key] = rec.Spec
	}
	t.mu.Lock()
	t.index = next
	t.mu.Unlock()
}

func (t *Table) Lookup(r *http.Request) (dsl.PipelineSpec, bool) {
	key := dsl.IngressRouteKey(r.Method, r.URL.Path)
	t.mu.RLock()
	spec, ok := t.index[key]
	t.mu.RUnlock()
	return spec, ok
}
