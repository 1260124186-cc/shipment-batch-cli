package service_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/1260124186-cc/shipment-batch-cli/internal/service"
	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func TestImportBatchesReadsEveryClosedDocument(t *testing.T) {
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "first.json")
	secondPath := filepath.Join(dir, "second.json")
	first := `{"batch_id":"first","shipments":[{"id":"S-300","destination":"Kyoto","priority":"standard","items":[{"sku":"labels","quantity":1}]}]}`
	second := `{"batch_id":"second","shipments":[{"id":"S-301","destination":"Kobe","priority":"express","items":[{"sku":"tape","quantity":2}]}]}`
	for path, contents := range map[string]string{firstPath: first, secondPath: second} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}

	planner := service.NewPlanner(store.NewMemoryManifestStore())
	imported, err := planner.ImportBatches(context.Background(), store.NewFileBatchSource([]string{firstPath, secondPath}))
	if err != nil {
		t.Fatalf("ImportBatches() error = %v", err)
	}
	if imported != 2 {
		t.Fatalf("ImportBatches() = %d, want 2", imported)
	}
}
