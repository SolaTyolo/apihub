package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/SolaTyolo/apihub/internal/admin"
	"github.com/SolaTyolo/apihub/internal/app"
	"github.com/SolaTyolo/apihub/internal/auth"
	"github.com/SolaTyolo/apihub/internal/config"
	"github.com/SolaTyolo/apihub/internal/connectors"
	"github.com/SolaTyolo/apihub/internal/engine"
	"github.com/SolaTyolo/apihub/internal/gateway"
	"github.com/SolaTyolo/apihub/internal/storage"
	"github.com/SolaTyolo/apihub/internal/telemetry"
	"github.com/SolaTyolo/apihub/pkg/dsl"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	shutdown, err := telemetry.Init(ctx, cfg.EnableTracing)
	if err != nil {
		log.Fatalf("telemetry: %v", err)
	}
	defer func() {
		_ = shutdown(context.Background())
	}()

	st, err := storage.Open(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer st.Close()

	baseTransport := http.DefaultTransport
	if cfg.EnableTracing {
		baseTransport = otelhttp.NewTransport(http.DefaultTransport)
	}
	reg := connectors.NewRegistry(baseTransport)
	runner := &engine.Runner{
		Reg:        reg,
		Connectors: map[string]dsl.ConnectorSpec{},
	}
	tab := gateway.NewTable()
	hub := &app.Hub{
		Store:      st,
		Table:      tab,
		Runner:     runner,
		PublicBase: cfg.PublicBasePath,
	}
	if err := hub.Reload(ctx); err != nil {
		log.Fatalf("reload: %v", err)
	}

	ah := &admin.Handlers{Hub: hub, Registry: reg}
	pipelineH := gateway.Handler(gateway.PipelineDeps{Runner: runner, Table: tab})

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/admin/v1", func(r chi.Router) {
		r.Use(auth.AdminMiddleware(cfg))
		r.Get("/connectors", ah.ListConnectors)
		r.Post("/connectors", ah.PostConnector)
		r.Get("/connectors/{id}/health", ah.ConnectorHealth)
		r.Get("/connectors/{id}", ah.GetConnector)
		r.Put("/connectors/{id}", ah.PutConnector)
		r.Delete("/connectors/{id}", ah.DeleteConnector)

		r.Get("/pipelines", ah.ListPipelines)
		r.Post("/pipelines", ah.CreatePipeline)
		r.Get("/pipelines/{id}/revisions", ah.ListPipelineRevisions)
		r.Get("/pipelines/{id}", ah.GetPipeline)
		r.Put("/pipelines/{id}", ah.UpdatePipeline)

		r.Post("/openapi/import", ah.ImportOpenAPI)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		auth.GatewayMiddleware(cfg)(pipelineH).ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           otelhttp.NewHandler(r, "apihub"),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s (db=%s)", cfg.Addr, cfg.Database.Driver)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(cctx)
}
