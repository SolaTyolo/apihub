package engine

import (
	"net/http"
	"strings"
)

// RequestView is a JSON-friendly snapshot of the incoming HTTP request.
type RequestView struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   map[string]string `json:"query"`
	Headers map[string]string `json:"headers"`
	Body    any               `json:"body"`
}

func NewRequestView(r *http.Request, body any) RequestView {
	q := map[string]string{}
	for k, vals := range r.URL.Query() {
		if len(vals) > 0 {
			q[k] = vals[0]
		}
	}
	h := map[string]string{}
	for k, vals := range r.Header {
		if len(vals) > 0 {
			h[strings.ToLower(k)] = vals[0]
		}
	}
	return RequestView{
		Method:  r.Method,
		Path:    r.URL.Path,
		Query:   q,
		Headers: h,
		Body:    body,
	}
}

// ExecContext is passed to CEL and step execution.
type ExecContext struct {
	Request RequestView    `json:"request"`
	Steps   map[string]any `json:"steps"`
}

func NewExecContext(r *http.Request, body any) ExecContext {
	return ExecContext{
		Request: NewRequestView(r, body),
		Steps:   map[string]any{},
	}
}

// ToMap returns a dyn-friendly top-level map for CEL (request, steps).
func (e ExecContext) ToMap() map[string]any {
	return map[string]any{
		"request": map[string]any{
			"method":  e.Request.Method,
			"path":    e.Request.Path,
			"query":   e.Request.Query,
			"headers": e.Request.Headers,
			"body":    e.Request.Body,
		},
		"steps": e.Steps,
	}
}
