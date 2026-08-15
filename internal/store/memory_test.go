package store

import (
	"context"
	"testing"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
)

func TestMemoryManifestStoreKeepsItsOwnItemSnapshot(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryManifestStore()
	manifest := domain.Manifest{
		ShipmentID: "S-120",
		Route:      "TOKYO-STANDARD",
		Contact:    domain.Contact{Name: "Aki", Phone: "03-0000-0000"},
		Items:      []domain.LineItem{{SKU: "tea", Quantity: 2}},
	}
	if err := memory.Save(ctx, manifest); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	manifest.Items[0].Quantity = 7

	stored, err := memory.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if stored[0].Items[0].Quantity != 2 {
		t.Fatalf("stored item quantity = %d, want 2", stored[0].Items[0].Quantity)
	}
}

func TestMemoryManifestStoreDoesNotExposeStoredItemSnapshot(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryManifestStore()
	manifest := domain.Manifest{
		ShipmentID: "S-121",
		Route:      "TOKYO-STANDARD",
		Contact:    domain.Contact{Name: "Aki", Phone: "03-0000-0000"},
		Items:      []domain.LineItem{{SKU: "tea", Quantity: 2}},
	}
	if err := memory.Replace(ctx, []domain.Manifest{manifest}); err != nil {
		t.Fatalf("Replace() error = %v", err)
	}

	listed, err := memory.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	listed[0].Items[0].Quantity = 7

	stored, err := memory.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if stored[0].Items[0].Quantity != 2 {
		t.Fatalf("stored item quantity = %d, want 2", stored[0].Items[0].Quantity)
	}
}
