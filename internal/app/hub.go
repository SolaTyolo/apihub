package app

import (
	"context"

	"github.com/SolaTyolo/apihub/internal/engine"
	"github.com/SolaTyolo/apihub/internal/gateway"
	"github.com/SolaTyolo/apihub/internal/storage"
	"github.com/SolaTyolo/apihub/pkg/dsl"
)

// Hub wires storage, routing, and execution.
type Hub struct {
	Store        *storage.Store
	Table        *gateway.Table
	Runner       *engine.Runner
	PublicBase   string
}

// Reload refreshes in-memory connectors and ingress routing from the database.
func (h *Hub) Reload(ctx context.Context) error {
	conns, err := h.Store.ListConnectors(ctx)
	if err != nil {
		return err
	}
	pipes, err := h.Store.ListPipelineHeads(ctx)
	if err != nil {
		return err
	}
	cm := make(map[string]dsl.ConnectorSpec, len(conns))
	for _, c := range conns {
		cm[c.ID] = c.Spec
	}
	h.Runner.SetConnectors(cm)
	h.Table.Reload(pipes, h.PublicBase)
	return nil
}
