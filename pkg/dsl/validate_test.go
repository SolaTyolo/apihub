package dsl

import "testing"

func TestValidateConnector_OK(t *testing.T) {
	err := ValidateConnector(ConnectorSpec{
		DSLVersion: CurrentDSLVersion,
		ID:         "x",
		BaseURL:    "https://a",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateConnector_Errors(t *testing.T) {
	for name, spec := range map[string]ConnectorSpec{
		"version": {DSLVersion: "0", ID: "a", BaseURL: "https://x"},
		"id":      {DSLVersion: CurrentDSLVersion, BaseURL: "https://x"},
		"base":    {DSLVersion: CurrentDSLVersion, ID: "a"},
	} {
		t.Run(name, func(t *testing.T) {
			if ValidateConnector(spec) == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestValidatePipeline_OK(t *testing.T) {
	err := ValidatePipeline(PipelineSpec{
		DSLVersion: CurrentDSLVersion,
		ID:         "p",
		Ingress:    Ingress{Method: "GET", Path: "/ok"},
		Steps: []Step{{
			ID: "a", Type: StepHTTPCall, ConnectorID: "c", Method: "GET", Path: "/u",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidatePipeline_IngressPathStar(t *testing.T) {
	err := ValidatePipeline(PipelineSpec{
		DSLVersion: CurrentDSLVersion,
		ID:         "p",
		Ingress:    Ingress{Method: "GET", Path: "/bad/*"},
		Steps: []Step{{
			ID: "a", Type: StepHTTPCall, ConnectorID: "c", Method: "GET", Path: "/u",
		}},
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
