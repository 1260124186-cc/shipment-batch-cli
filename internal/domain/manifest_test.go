package domain

import "testing"

func TestNewManifestUsesReceivingDeskForMissingContact(t *testing.T) {
	manifest, err := NewManifest(Shipment{
		ID:          "S-100",
		Destination: "Tokyo",
		Priority:    "express",
		Items:       []LineItem{{SKU: "tea", Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("NewManifest() error = %v", err)
	}
	if manifest.Contact.Name != "Receiving desk" || manifest.Route != "TOKYO-EXPRESS" {
		t.Fatalf("manifest = %#v", manifest)
	}
}

func TestNewManifestKeepsItsOwnItemSnapshot(t *testing.T) {
	items := []LineItem{{SKU: "tea", Quantity: 2}}
	manifest, err := NewManifest(Shipment{
		ID:          "S-110",
		Destination: "Tokyo",
		Priority:    "standard",
		Items:       items,
	})
	if err != nil {
		t.Fatalf("NewManifest() error = %v", err)
	}
	items[0].Quantity = 9
	if manifest.Items[0].Quantity != 2 {
		t.Fatalf("manifest item quantity = %d, want 2", manifest.Items[0].Quantity)
	}
}
