package store

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
)

func DecodeBatch(reader io.Reader) (domain.Batch, error) {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	var batch domain.Batch
	if err := decoder.Decode(&batch); err != nil {
		return domain.Batch{}, fmt.Errorf("decode batch: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return domain.Batch{}, fmt.Errorf("decode batch: expected one JSON document")
	}
	return batch, nil
}
