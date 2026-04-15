package connectors

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/SolaTyolo/apihub/pkg/dsl"
)

// Registry resolves connector specs and builds HTTP clients.
type Registry struct {
	HTTP *http.Client
}

func NewRegistry(rt http.RoundTripper) *Registry {
	return &Registry{
		HTTP: &http.Client{
			Timeout:   60 * time.Second,
			Transport: rt,
		},
	}
}

// ClientFor returns a shallow copy of the default client with per-connector timeout.
func (r *Registry) ClientFor(spec dsl.ConnectorSpec) *http.Client {
	timeout := time.Duration(spec.TimeoutSeconds) * time.Second
	if spec.TimeoutSeconds <= 0 {
		timeout = 30 * time.Second
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: r.HTTP.Transport,
	}
}

// BaseURL normalizes connector base URL.
func BaseURL(spec dsl.ConnectorSpec) string {
	return strings.TrimRight(strings.TrimSpace(spec.BaseURL), "/")
}

// BuildURL joins base and path.
func BuildURL(spec dsl.ConnectorSpec, path string) string {
	b := BaseURL(spec)
	p := strings.TrimSpace(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return b + p
}

// Ping performs optional health check.
func (r *Registry) Ping(ctx context.Context, spec dsl.ConnectorSpec) error {
	client := r.ClientFor(spec)
	path := strings.TrimSpace(spec.HealthPath)
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := BuildURL(spec, path)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	for k, v := range spec.DefaultHeaders {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return nil
}
