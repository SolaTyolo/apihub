package openapi

import (
	"testing"
)

func TestParse_MinimalOpenAPI3(t *testing.T) {
	raw := `{
  "openapi": "3.0.0",
  "servers": [{"url": "https://api.example.com/v1"}],
  "paths": {
    "/pets": {
      "get": { "operationId": "listPets" }
    }
  }
}`
	doc, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := BuildConnector(doc, "petstore")
	if err != nil {
		t.Fatal(err)
	}
	if conn.BaseURL != "https://api.example.com/v1" || conn.ID != "petstore" {
		t.Fatalf("%+v", conn)
	}
	pipes, err := PlaceholderPipelines(doc, "petstore")
	if err != nil || len(pipes) != 1 {
		t.Fatalf("pipes=%d err=%v", len(pipes), err)
	}
	if pipes[0].Ingress.Method != "GET" || pipes[0].Steps[0].Path != "/pets" {
		t.Fatalf("%+v", pipes[0])
	}
}

func TestParse_RejectsNonV3(t *testing.T) {
	_, err := Parse([]byte(`{"swagger":"2.0"}`))
	if err == nil {
		t.Fatal("expected error")
	}
}
