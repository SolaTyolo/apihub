package dsl

import "time"

const CurrentDSLVersion = "1"

// ConnectorSpec defines an upstream HTTP endpoint group.
type ConnectorSpec struct {
	DSLVersion string `json:"dslVersion" yaml:"dslVersion"`
	ID         string `json:"id" yaml:"id"`
	BaseURL    string `json:"baseURL" yaml:"baseURL"`
	// DefaultHeaders sent on every request unless overridden by step.
	DefaultHeaders map[string]string `json:"defaultHeaders,omitempty" yaml:"defaultHeaders,omitempty"`
	TimeoutSeconds int               `json:"timeoutSeconds,omitempty" yaml:"timeoutSeconds,omitempty"`
	// HealthPath optional relative path for ping (GET).
	HealthPath string `json:"healthPath,omitempty" yaml:"healthPath,omitempty"`
}

// PipelineSpec is a versioned orchestration definition.
type PipelineSpec struct {
	DSLVersion string `json:"dslVersion" yaml:"dslVersion"`
	ID         string `json:"id" yaml:"id"`
	Ingress    Ingress `json:"ingress" yaml:"ingress"`
	Steps      []Step  `json:"steps" yaml:"steps"`
	// OutputCEL optional expr-lang expression (JSON key outputCel) evaluated against execution context.
	// If empty, the last step's output is returned as JSON.
	OutputCEL string `json:"outputCel,omitempty" yaml:"outputCel,omitempty"`
}

type Ingress struct {
	Method string `json:"method" yaml:"method"`
	Path   string `json:"path" yaml:"path"`
}

// StepType constants.
const (
	StepHTTPCall = "http_call"
	StepTransform = "transform"
)

// Step is one unit in a pipeline.
type Step struct {
	ID            string            `json:"id" yaml:"id"`
	Type          string            `json:"type" yaml:"type"`
	ConnectorID   string            `json:"connectorId,omitempty" yaml:"connectorId,omitempty"`
	Method        string            `json:"method,omitempty" yaml:"method,omitempty"`
	Path          string            `json:"path,omitempty" yaml:"path,omitempty"`
	Headers       map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	Body          any               `json:"body,omitempty" yaml:"body,omitempty"`
	// TransformCEL for type transform: expr-lang expression (JSON key transformCel) returning a value stored as this step output.
	TransformCEL string `json:"transformCel,omitempty" yaml:"transformCel,omitempty"`
}

// OpenAPIImportRequest is the admin payload for importing a spec.
type OpenAPIImportRequest struct {
	ConnectorID string `json:"connectorId"`
	// RawJSON is the OpenAPI 3 document as JSON string (preferred for API).
	RawJSON string `json:"rawJson"`
	// GenerateIngress if true, creates placeholder pipelines per operation (optional MVP).
	GeneratePlaceholderPipelines bool `json:"generatePlaceholderPipelines,omitempty"`
}

// OpenAPIImportResult summarizes what was created.
type OpenAPIImportResult struct {
	ConnectorID string   `json:"connectorId"`
	BaseURL     string   `json:"baseURL"`
	Operations  int      `json:"operations"`
	PipelineIDs []string `json:"pipelineIds,omitempty"`
}

// ConnectorRecord is persisted metadata + spec.
type ConnectorRecord struct {
	ID        string        `json:"id"`
	Spec      ConnectorSpec `json:"spec"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
}

// PipelineRecord is a revision of a pipeline.
type PipelineRecord struct {
	ID        string       `json:"id"`
	Revision  int64        `json:"revision"`
	Spec      PipelineSpec `json:"spec"`
	CreatedAt time.Time    `json:"createdAt"`
}
