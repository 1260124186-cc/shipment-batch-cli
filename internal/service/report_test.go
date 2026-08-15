package service_test

import (
	"context"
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

func TestRenderReportKeepsTheStoredContactSnapshot(t *testing.T) {
	contact := &domain.Contact{Name: "Mika", Phone: "03-2222-3333"}
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	_, err := planner.BuildAndStore(context.Background(), domain.Batch{
		ID: "evening",
		Shipments: []domain.Shipment{
			{
				ID:          "S-210",
				Destination: "Yokohama",
				Priority:    "standard",
				Contact:     contact,
				Items:       []domain.LineItem{{SKU: "wrap", Quantity: 1}},
			},
		},
	})
	if err != nil {
		t.Fatalf("BuildAndStore() error = %v", err)
	}
	contact.Name = "Changed after planning"

	report, err := planner.RenderReport(context.Background())
	if err != nil {
		t.Fatalf("RenderReport() error = %v", err)
	}
	if !strings.Contains(report, "contact=Mika") || strings.Contains(report, "Changed after planning") {
		t.Fatalf("report = %q", report)
	}
}

func TestRenderReportDoesNotShareContactsWithReturnedManifests(t *testing.T) {
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	manifests, err := planner.BuildAndStore(context.Background(), domain.Batch{
		ID: "late",
		Shipments: []domain.Shipment{
			{
				ID:          "S-211",
				Destination: "Yokohama",
				Priority:    "standard",
				Contact:     &domain.Contact{Name: "Noa", Phone: "03-4444-5555"},
				Items:       []domain.LineItem{{SKU: "wrap", Quantity: 1}},
			},
		},
	})
	if err != nil {
		t.Fatalf("BuildAndStore() error = %v", err)
	}
	manifests[0].Contact.Name = "Changed returned manifest"

	report, err := planner.RenderReport(context.Background())
	if err != nil {
		t.Fatalf("RenderReport() error = %v", err)
	}
	if !strings.Contains(report, "contact=Noa") || strings.Contains(report, "Changed returned manifest") {
		t.Fatalf("report = %q", report)
	}
}
