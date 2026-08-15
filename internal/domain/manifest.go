package domain

import (
	"fmt"
	"strings"
)

type Manifest struct {
	ShipmentID string     `json:"shipment_id"`
	Route      string     `json:"route"`
	Contact    Contact    `json:"contact"`
	Items      []LineItem `json:"items"`
}

func NewManifest(shipment Shipment) (Manifest, error) {
	if err := ValidateShipment(shipment); err != nil {
		return Manifest{}, err
	}

	contact := Contact{Name: "Receiving desk", Phone: "pending"}
	if shipment.Contact != nil {
		contact = *shipment.Contact
	}

	return Manifest{
		ShipmentID: shipment.ID,
		Route:      routeFor(shipment.Destination, shipment.Priority),
		Contact:    contact,
		Items:      cloneLineItems(shipment.Items),
	}, nil
}

func cloneLineItems(items []LineItem) []LineItem {
	if items == nil {
		return nil
	}

	snapshot := make([]LineItem, len(items))
	copy(snapshot, items)
	return snapshot
}

func routeFor(destination, priority string) string {
	return fmt.Sprintf("%s-%s", strings.ToUpper(strings.ReplaceAll(destination, " ", "_")), strings.ToUpper(priority))
}
