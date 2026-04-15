package openapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/SolaTyolo/apihub/pkg/dsl"
)

// Parse validates JSON and returns the raw document for further processing.
func Parse(raw []byte) (map[string]json.RawMessage, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc["openapi"] == nil && doc["swagger"] != nil {
		return nil, fmt.Errorf("only OpenAPI 3.x JSON is supported")
	}
	var ver string
	if err := json.Unmarshal(doc["openapi"], &ver); err != nil || !strings.HasPrefix(strings.TrimSpace(ver), "3.") {
		return nil, fmt.Errorf("openapi field must be a 3.x semver string")
	}
	return doc, nil
}

// BuildConnector derives a connector spec from servers[0].url.
func BuildConnector(doc map[string]json.RawMessage, connectorID string) (dsl.ConnectorSpec, error) {
	if strings.TrimSpace(connectorID) == "" {
		return dsl.ConnectorSpec{}, fmt.Errorf("connectorId is required")
	}
	base, err := firstServerURL(doc)
	if err != nil {
		return dsl.ConnectorSpec{}, err
	}
	return dsl.ConnectorSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         connectorID,
		BaseURL:    base,
	}, nil
}

func firstServerURL(doc map[string]json.RawMessage) (string, error) {
	raw, ok := doc["servers"]
	if !ok {
		return "", fmt.Errorf("OpenAPI servers array is required for import")
	}
	var servers []struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &servers); err != nil {
		return "", err
	}
	if len(servers) == 0 || strings.TrimSpace(servers[0].URL) == "" {
		return "", fmt.Errorf("servers[0].url is required for import")
	}
	return strings.TrimRight(strings.TrimSpace(servers[0].URL), "/"), nil
}

// PlaceholderPipelines generates one pipeline per operation with a single http_call step.
func PlaceholderPipelines(doc map[string]json.RawMessage, connectorID string) ([]dsl.PipelineSpec, error) {
	rawPaths, ok := doc["paths"]
	if !ok {
		return nil, nil
	}
	var paths map[string]json.RawMessage
	if err := json.Unmarshal(rawPaths, &paths); err != nil {
		return nil, err
	}
	methods := []string{
		http.MethodGet, http.MethodPut, http.MethodPost,
		http.MethodDelete, http.MethodHead, http.MethodPatch,
	}
	var out []dsl.PipelineSpec
	for path, itemRaw := range paths {
		var item map[string]json.RawMessage
		if err := json.Unmarshal(itemRaw, &item); err != nil {
			continue
		}
		for _, method := range methods {
			opRaw, ok := item[strings.ToLower(method)]
			if !ok || len(opRaw) == 0 {
				continue
			}
			var op struct {
				OperationID string `json:"operationId"`
			}
			_ = json.Unmarshal(opRaw, &op)
			opID := strings.TrimSpace(op.OperationID)
			if opID == "" {
				opID = sanitizeID(method + "_" + path)
			}
			pipeID := sanitizeID(connectorID + "__" + opID)
			ingressPath := fmt.Sprintf("/imported/%s/%s", sanitizePathSeg(connectorID), sanitizePathSeg(opID))
			stepPath := path
			if !strings.HasPrefix(stepPath, "/") {
				stepPath = "/" + stepPath
			}
			out = append(out, dsl.PipelineSpec{
				DSLVersion: dsl.CurrentDSLVersion,
				ID:         pipeID,
				Ingress: dsl.Ingress{
					Method: method,
					Path:   ingressPath,
				},
				Steps: []dsl.Step{
					{
						ID:          "call",
						Type:        dsl.StepHTTPCall,
						ConnectorID: connectorID,
						Method:      method,
						Path:        stepPath,
					},
				},
			})
		}
	}
	return out, nil
}

func sanitizeID(s string) string {
	b := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b = append(b, r)
		default:
			b = append(b, '_')
		}
	}
	return strings.Trim(strings.Trim(string(b), "_"), "-")
}

func sanitizePathSeg(s string) string {
	return strings.ReplaceAll(sanitizeID(s), "/", "_")
}
