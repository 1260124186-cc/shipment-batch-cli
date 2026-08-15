package domain

import "testing"

func TestValidateBatchRejectsDuplicateShipmentIDs(t *testing.T) {
	err := ValidateBatch(Batch{
		ID: "morning",
		Shipments: []Shipment{
			{ID: "S-100", Destination: "Tokyo", Priority: "standard", Items: []LineItem{{SKU: "tea", Quantity: 1}}},
			{ID: "S-100", Destination: "Osaka", Priority: "express", Items: []LineItem{{SKU: "cups", Quantity: 1}}},
		},
	})
	if err == nil {
		t.Fatal("ValidateBatch() error = nil, want duplicate shipment error")
	}
}
