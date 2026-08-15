package domain

import (
	"fmt"
	"strings"
)

type Manifest struct {
	ShipmentID string     `json:"shipment_id"`
	Route      string     `json:"route"`
	Contact    *Contact   `json:"contact"`
	Items      []LineItem `json:"items"`
}

func NewManifest(shipment Shipment) (Manifest, error) {
	if err := ValidateShipment(shipment); err != nil {
		return Manifest{}, err
	}

	items := make([]LineItem, len(shipment.Items))
	copy(items, shipment.Items)
	return Manifest{
		ShipmentID: shipment.ID,
		Route:      routeFor(shipment.Destination, shipment.Priority),
		Contact:    contactForManifest(shipment.Contact),
		Items:      items,
	}, nil
}

func contactForManifest(contact *Contact) *Contact {
	if contact == nil {
		return &Contact{Name: "Receiving desk"}
	}

	clone := *contact
	return &clone
}

func routeFor(destination, priority string) string {
	return fmt.Sprintf("%s-%s", strings.ToUpper(strings.ReplaceAll(destination, " ", "_")), strings.ToUpper(priority))
}
