package service_test

import (
	"context"
	"errors"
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

func TestBuildAndStoreStopsBeforePersistenceWhenTheContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	planner := service.NewPlanner(store.NewMemoryManifestStore())
	_, err := planner.BuildAndStore(ctx, domain.Batch{
		ID: "canceled-write",
		Shipments: []domain.Shipment{
			{ID: "S-500", Destination: "Sapporo", Priority: "standard", Items: []domain.LineItem{{SKU: "labels", Quantity: 1}}},
		},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("BuildAndStore() error = %v, want context canceled", err)
	}
}
