package service

import (
	"context"
	"fmt"
	"io"

	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func (p *Planner) ImportBatches(ctx context.Context, source store.BatchDocumentSource) (int, error) {
	imported := 0
	for {
		reader, err := source.OpenNext(ctx)
		if err == io.EOF {
			return imported, nil
		}
		if err != nil {
			return 0, fmt.Errorf("open batch document: %w", err)
		}

		batch, err := store.DecodeBatch(reader)
		closeErr := reader.Close()
		if err != nil {
			return 0, fmt.Errorf("decode batch document: %w", err)
		}
		if closeErr != nil {
			return 0, fmt.Errorf("close batch document: %w", closeErr)
		}
		if _, err := p.BuildAndStore(ctx, batch); err != nil {
			return 0, fmt.Errorf("import batch %q: %w", batch.ID, err)
		}
		imported++
	}
}
