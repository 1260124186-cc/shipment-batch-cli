package domain

import (
	"fmt"
	"strings"
)

func ValidateBatch(batch Batch) error {
	if strings.TrimSpace(batch.ID) == "" {
		return fmt.Errorf("batch id is required")
	}
	if len(batch.Shipments) == 0 {
		return fmt.Errorf("batch %q has no shipments", batch.ID)
	}

	seen := make(map[string]struct{}, len(batch.Shipments))
	for _, shipment := range batch.Shipments {
		if err := ValidateShipment(shipment); err != nil {
			return fmt.Errorf("batch %q: %w", batch.ID, err)
		}
		// 同一批次内运单号必须唯一，避免重复运单号覆盖已有发运清单
		if _, exists := seen[shipment.ID]; exists {
			return fmt.Errorf("batch %q has duplicate shipment id %q", batch.ID, shipment.ID)
		}
		seen[shipment.ID] = struct{}{}
	}
	return nil
}

func ValidateShipment(shipment Shipment) error {
	if strings.TrimSpace(shipment.ID) == "" {
		return fmt.Errorf("shipment id is required")
	}
	if strings.TrimSpace(shipment.Destination) == "" {
		return fmt.Errorf("shipment %q has no destination", shipment.ID)
	}
	if shipment.Priority != "standard" && shipment.Priority != "express" {
		return fmt.Errorf("shipment %q has unsupported priority %q", shipment.ID, shipment.Priority)
	}
	if len(shipment.Items) == 0 {
		return fmt.Errorf("shipment %q has no items", shipment.ID)
	}
	for _, item := range shipment.Items {
		if strings.TrimSpace(item.SKU) == "" || item.Quantity <= 0 {
			return fmt.Errorf("shipment %q has an invalid item", shipment.ID)
		}
	}
	return nil
}
