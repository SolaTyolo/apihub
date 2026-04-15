package dsl

import (
	"fmt"
	"net/http"
	"strings"
)

func ValidateConnector(s ConnectorSpec) error {
	if s.DSLVersion == "" {
		return fmt.Errorf("dslVersion is required")
	}
	if s.DSLVersion != CurrentDSLVersion {
		return fmt.Errorf("unsupported dslVersion %q (supported: %s)", s.DSLVersion, CurrentDSLVersion)
	}
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("connector id is required")
	}
	if strings.TrimSpace(s.BaseURL) == "" {
		return fmt.Errorf("baseURL is required")
	}
	return nil
}

func ValidatePipeline(s PipelineSpec) error {
	if s.DSLVersion == "" {
		return fmt.Errorf("dslVersion is required")
	}
	if s.DSLVersion != CurrentDSLVersion {
		return fmt.Errorf("unsupported dslVersion %q (supported: %s)", s.DSLVersion, CurrentDSLVersion)
	}
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("pipeline id is required")
	}
	if err := validateIngress(s.Ingress); err != nil {
		return err
	}
	if len(s.Steps) == 0 {
		return fmt.Errorf("at least one step is required")
	}
	seen := map[string]struct{}{}
	for i, st := range s.Steps {
		if err := validateStep(st, i); err != nil {
			return err
		}
		if _, ok := seen[st.ID]; ok {
			return fmt.Errorf("duplicate step id %q", st.ID)
		}
		seen[st.ID] = struct{}{}
	}
	return nil
}

func validateIngress(in Ingress) error {
	m := strings.ToUpper(strings.TrimSpace(in.Method))
	if m == "" {
		return fmt.Errorf("ingress.method is required")
	}
	if _, ok := allowedMethods[m]; !ok {
		return fmt.Errorf("ingress.method %q is not allowed", in.Method)
	}
	p := strings.TrimSpace(in.Path)
	if p == "" {
		return fmt.Errorf("ingress.path is required")
	}
	if !strings.HasPrefix(p, "/") {
		return fmt.Errorf("ingress.path must start with /")
	}
	// Reject patterns that break chi static routing assumptions.
	if strings.Contains(p, "*") {
		return fmt.Errorf("ingress.path must not contain *")
	}
	return nil
}

var allowedMethods = map[string]struct{}{
	http.MethodGet: {}, http.MethodPost: {}, http.MethodPut: {},
	http.MethodPatch: {}, http.MethodDelete: {}, http.MethodHead: {},
}

func validateStep(st Step, index int) error {
	if strings.TrimSpace(st.ID) == "" {
		return fmt.Errorf("step[%d].id is required", index)
	}
	switch st.Type {
	case StepHTTPCall:
		if strings.TrimSpace(st.ConnectorID) == "" {
			return fmt.Errorf("step[%s].connectorId is required for http_call", st.ID)
		}
		if strings.TrimSpace(st.Method) == "" {
			return fmt.Errorf("step[%s].method is required for http_call", st.ID)
		}
		if _, ok := allowedMethods[strings.ToUpper(strings.TrimSpace(st.Method))]; !ok {
			return fmt.Errorf("step[%s].method not allowed", st.ID)
		}
		if strings.TrimSpace(st.Path) == "" {
			return fmt.Errorf("step[%s].path is required for http_call", st.ID)
		}
		if !strings.HasPrefix(st.Path, "/") {
			return fmt.Errorf("step[%s].path must start with /", st.ID)
		}
	case StepTransform:
		if strings.TrimSpace(st.TransformCEL) == "" {
			return fmt.Errorf("step[%s].transformCel is required for transform", st.ID)
		}
	default:
		return fmt.Errorf("step[%s].type %q is unknown", st.ID, st.Type)
	}
	return nil
}

// IngressRouteKey returns a stable key for indexing routes.
func IngressRouteKey(method, path string) string {
	return strings.ToUpper(strings.TrimSpace(method)) + " " + strings.TrimSpace(path)
}

// ChiPattern returns a chi URL pattern for static paths.
func ChiPattern(path string) string {
	p := strings.TrimSpace(path)
	if p == "" {
		return "/"
	}
	// chi expects patterns without trailing slash ambiguity for root
	return p
}

// MatchRoute verifies method/path against ingress (exact path match).
func MatchRoute(r *http.Request, in Ingress) bool {
	if strings.ToUpper(r.Method) != strings.ToUpper(strings.TrimSpace(in.Method)) {
		return false
	}
	return r.URL.Path == strings.TrimSpace(in.Path)
}
