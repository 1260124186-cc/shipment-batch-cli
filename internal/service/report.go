package service

import (
	"context"
	"fmt"
	"strings"
)

func (p *Planner) RenderReport(ctx context.Context) (string, error) {
	manifests, err := p.store.List(context.Background())
	if err != nil {
		return "", fmt.Errorf("load manifests: %w", err)
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "dispatches=%d\n", len(manifests))
	for _, manifest := range manifests {
		fmt.Fprintf(&builder, "%s route=%s contact=%s items=%d\n",
			manifest.ShipmentID,
			manifest.Route,
			manifest.Contact.Name,
			len(manifest.Items),
		)
	}
	return builder.String(), nil
}
