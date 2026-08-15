package service

import (
	"context"
	"fmt"
	"io"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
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
			return imported, fmt.Errorf("open batch document: %w", err)
		}

		// 处理完当前文档后立即关闭，释放底层文件句柄，确保能继续打开下一份文档
		batch, decodeErr := store.DecodeBatch(reader)
		closeErr := reader.Close()
		if decodeErr != nil {
			return imported, fmt.Errorf("decode batch document: %w", decodeErr)
		}
		if closeErr != nil {
			return imported, fmt.Errorf("close batch document: %w", closeErr)
		}
		if err := p.importBatch(ctx, batch); err != nil {
			return imported, err
		}
		imported++
	}
}

func (p *Planner) importBatch(ctx context.Context, batch domain.Batch) error {
	if _, err := p.BuildAndStore(ctx, batch); err != nil {
		return fmt.Errorf("import batch %q: %w", batch.ID, err)
	}
	return nil
}
