package service

import (
	"context"
	"fmt"

	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func (p *Planner) ImportBatches(ctx context.Context, source store.BatchDocumentSource) (int, error) {
	batches, err := store.LoadBatches(ctx, source)
	if err != nil {
		return 0, fmt.Errorf("load batch documents: %w", err)
	}

	for _, batch := range batches {
		if _, err := p.BuildAndStore(ctx, batch); err != nil {
			return 0, fmt.Errorf("import batch %q: %w", batch.ID, err)
		}
	}
	return len(batches), nil
}
