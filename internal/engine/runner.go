package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/SolaTyolo/apihub/internal/connectors"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

// Runner executes pipelines against upstream connectors.
type Runner struct {
	Reg *connectors.Registry
	mu  sync.RWMutex
	// Connectors is keyed by connector id.
	Connectors map[string]dsl.ConnectorSpec
}

// SetConnectors replaces the connector map (used after admin mutations).
func (rn *Runner) SetConnectors(m map[string]dsl.ConnectorSpec) {
	rn.mu.Lock()
	rn.Connectors = m
	rn.mu.Unlock()
}

func (rn *Runner) getConnector(id string) (dsl.ConnectorSpec, bool) {
	rn.mu.RLock()
	defer rn.mu.RUnlock()
	c, ok := rn.Connectors[id]
	return c, ok
}

func (rn *Runner) Run(ctx context.Context, pipe dsl.PipelineSpec, r *http.Request, body any) (any, int, error) {
	ex := NewExecContext(r, body)
	vars := ex.ToMap()

	for _, step := range pipe.Steps {
		switch step.Type {
		case dsl.StepHTTPCall:
			spec, ok := rn.getConnector(step.ConnectorID)
			if !ok {
				return nil, http.StatusBadGateway, fmt.Errorf("unknown connector %q", step.ConnectorID)
			}
			out, err := rn.runHTTPCall(ctx, spec, step)
			if err != nil {
				return map[string]any{"error": err.Error(), "step": step.ID}, http.StatusBadGateway, err
			}
			ex.Steps[step.ID] = out
			vars = ex.ToMap()
		case dsl.StepTransform:
			v, err := evalExpr(step.TransformCEL, vars)
			if err != nil {
				return map[string]any{"error": err.Error(), "step": step.ID}, http.StatusInternalServerError, err
			}
			ex.Steps[step.ID] = v
			vars = ex.ToMap()
		default:
			return nil, http.StatusInternalServerError, fmt.Errorf("unknown step type %q", step.Type)
		}
	}

	if strings.TrimSpace(pipe.OutputCEL) != "" {
		v, err := evalExpr(pipe.OutputCEL, vars)
		if err != nil {
			return map[string]any{"error": err.Error()}, http.StatusInternalServerError, err
		}
		return v, http.StatusOK, nil
	}

	if len(pipe.Steps) == 0 {
		return map[string]any{}, http.StatusOK, nil
	}
	last := pipe.Steps[len(pipe.Steps)-1]
	return ex.Steps[last.ID], http.StatusOK, nil
}

func (rn *Runner) runHTTPCall(ctx context.Context, spec dsl.ConnectorSpec, step dsl.Step) (any, error) {
	client := rn.Reg.ClientFor(spec)
	u := connectors.BuildURL(spec, step.Path)
	method := strings.ToUpper(strings.TrimSpace(step.Method))

	var bodyReader io.Reader
	if step.Body != nil && method != http.MethodGet && method != http.MethodHead {
		b, err := json.Marshal(step.Body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, err
	}
	for k, v := range spec.DefaultHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range step.Headers {
		req.Header.Set(k, v)
	}
	if bodyReader != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return map[string]any{"status": resp.StatusCode}, nil
	}
	var parsed any
	if err := json.Unmarshal(b, &parsed); err != nil {
		return map[string]any{"raw": string(b), "status": resp.StatusCode}, nil
	}
	if resp.StatusCode >= 500 {
		return parsed, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return map[string]any{"status": resp.StatusCode, "body": parsed}, nil
}
