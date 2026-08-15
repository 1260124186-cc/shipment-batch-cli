package service_test

import (
	"context"
	"strings"
	"testing"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
	"github.com/1260124186-cc/shipment-batch-cli/internal/service"
	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func TestBuildAndStoreReplacesPreviousBatch(t *testing.T) {
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	batch := domain.Batch{
		ID: "morning",
		Shipments: []domain.Shipment{
			{ID: "S-100", Destination: "Tokyo", Priority: "standard", Items: []domain.LineItem{{SKU: "tea", Quantity: 2}}},
			{ID: "S-101", Destination: "Osaka", Priority: "express", Items: []domain.LineItem{{SKU: "cups", Quantity: 1}}},
		},
	}
	manifests, err := planner.BuildAndStore(context.Background(), batch)
	if err != nil {
		t.Fatalf("BuildAndStore() error = %v", err)
	}
	if len(manifests) != 2 || manifests[1].Route != "OSAKA-EXPRESS" {
		t.Fatalf("manifests = %#v", manifests)
	}
}

func TestBuildAndStoreRejectsDuplicateIDsWithoutReplacingTheCurrentBatch(t *testing.T) {
	ctx := context.Background()
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	_, err := planner.BuildAndStore(ctx, domain.Batch{
		ID: "initial",
		Shipments: []domain.Shipment{
			{ID: "S-400", Destination: "Sendai", Priority: "standard", Items: []domain.LineItem{{SKU: "labels", Quantity: 1}}},
		},
	})
	if err != nil {
		t.Fatalf("BuildAndStore() initial error = %v", err)
	}

	_, err = planner.BuildAndStore(ctx, domain.Batch{
		ID: "replacement",
		Shipments: []domain.Shipment{
			{ID: "S-401", Destination: "Fukuoka", Priority: "standard", Items: []domain.LineItem{{SKU: "tape", Quantity: 1}}},
			{ID: "S-401", Destination: "Fukuoka", Priority: "express", Items: []domain.LineItem{{SKU: "boxes", Quantity: 1}}},
		},
	})
	if err == nil {
		t.Fatal("BuildAndStore() duplicate error = nil")
	}

	report, err := planner.RenderReport(ctx)
	if err != nil {
		t.Fatalf("RenderReport() error = %v", err)
	}
	if !strings.Contains(report, "S-400 route=SENDAI-STANDARD") || strings.Contains(report, "S-401") {
		t.Fatalf("report after rejected batch = %q", report)
	}
}
