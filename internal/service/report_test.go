package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
	"github.com/1260124186-cc/shipment-batch-cli/internal/service"
	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func TestRenderReportIncludesEveryManifest(t *testing.T) {
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	_, err := planner.BuildAndStore(context.Background(), domain.Batch{
		ID: "afternoon",
		Shipments: []domain.Shipment{
			{ID: "S-200", Destination: "Nagoya", Priority: "standard", Items: []domain.LineItem{{SKU: "labels", Quantity: 3}}},
		},
	})
	if err != nil {
		t.Fatalf("BuildAndStore() error = %v", err)
	}
	report, err := planner.RenderReport(context.Background())
	if err != nil {
		t.Fatalf("RenderReport() error = %v", err)
	}
	if !strings.Contains(report, "dispatches=1") || !strings.Contains(report, "S-200 route=NAGOYA-STANDARD") {
		t.Fatalf("report = %q", report)
	}
}

func TestRenderReportHonorsCanceledContext(t *testing.T) {
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := planner.RenderReport(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RenderReport() error = %v, want context canceled", err)
	}
}
