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
