package storage

import (
	"context"
	"testing"

	"github.com/SolaTyolo/apihub/internal/config"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

func openTestDB(t *testing.T) *Store {
	t.Helper()
	st, err := Open(context.Background(), config.Database{Driver: "sqlite", DSN: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestStore_ConnectorCRUD(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	spec := dsl.ConnectorSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         "c1",
		BaseURL:    "https://example.com",
	}
	rec, err := s.UpsertConnector(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Spec.BaseURL != spec.BaseURL {
		t.Fatalf("got %+v", rec)
	}
	got, err := s.GetConnector(ctx, "c1")
	if err != nil || got == nil || got.ID != "c1" {
		t.Fatalf("get err=%v rec=%v", err, got)
	}
	list, err := s.ListConnectors(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list %+v err=%v", list, err)
	}
	spec.BaseURL = "https://example.org"
	if _, err := s.UpsertConnector(ctx, spec); err != nil {
		t.Fatal(err)
	}
	got2, err := s.GetConnector(ctx, "c1")
	if err != nil || got2.Spec.BaseURL != "https://example.org" {
		t.Fatalf("update %+v err=%v", got2, err)
	}
	if err := s.DeleteConnector(ctx, "c1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteConnector(ctx, "c1"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStore_PipelineRevisions(t *testing.T) {
	s := openTestDB(t)
	ctx := context.Background()
	p1 := dsl.PipelineSpec{
		DSLVersion: dsl.CurrentDSLVersion,
		ID:         "pipe1",
		Ingress:    dsl.Ingress{Method: "GET", Path: "/a"},
		Steps: []dsl.Step{{
			ID: "s1", Type: dsl.StepTransform, TransformCEL: `"v1"`, // expr string literal
		}},
	}
	r1, err := s.CreatePipelineRevision(ctx, p1)
	if err != nil || r1.Revision != 1 {
		t.Fatalf("r1=%+v err=%v", r1, err)
	}
	p1.Steps[0].TransformCEL = `"v2"`
	r2, err := s.CreatePipelineRevision(ctx, p1)
	if err != nil || r2.Revision != 2 {
		t.Fatalf("r2=%+v err=%v", r2, err)
	}
	latest, err := s.GetPipeline(ctx, "pipe1", 0)
	if err != nil || latest == nil || latest.Revision != 2 {
		t.Fatalf("latest %+v err=%v", latest, err)
	}
	heads, err := s.ListPipelineHeads(ctx)
	if err != nil || len(heads) != 1 || heads[0].Revision != 2 {
		t.Fatalf("heads %+v err=%v", heads, err)
	}
	revs, err := s.ListPipelineRevisions(ctx, "pipe1")
	if err != nil || len(revs) != 2 {
		t.Fatalf("revs %+v err=%v", revs, err)
	}
	old, err := s.GetPipeline(ctx, "pipe1", 1)
	if err != nil || old == nil || old.Revision != 1 {
		t.Fatalf("old %+v err=%v", old, err)
	}
}
