package store

import (
	"strings"
	"testing"
)

func TestDecodeBatchRejectsUnknownFields(t *testing.T) {
	_, err := DecodeBatch(strings.NewReader(`{"batch_id":"morning","shipments":[],"extra":true}`))
	if err == nil {
		t.Fatal("DecodeBatch() error = nil, want unknown-field error")
	}
}
