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

	// 深拷贝货品明细，断开与入参切片的共享，保证清单不受调用方后续修改影响
	items := make([]LineItem, len(shipment.Items))
	copy(items, shipment.Items)

	return Manifest{
		ShipmentID: shipment.ID,
		Route:      routeFor(shipment.Destination, shipment.Priority),
		Contact:    contact,
		Items:      items,
	}, nil
}

func routeFor(destination, priority string) string {
	return fmt.Sprintf("%s-%s", strings.ToUpper(strings.ReplaceAll(destination, " ", "_")), strings.ToUpper(priority))
}
