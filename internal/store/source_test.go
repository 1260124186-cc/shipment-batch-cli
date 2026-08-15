package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFileBatchSourceRequiresClosingBeforeTheNextDocument(t *testing.T) {
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "first.json")
	secondPath := filepath.Join(dir, "second.json")
	for _, path := range []string{firstPath, secondPath} {
		if err := os.WriteFile(path, []byte(`{"batch_id":"one","shipments":[]}`), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}

	source := NewFileBatchSource([]string{firstPath, secondPath})
	first, err := source.OpenNext(context.Background())
	if err != nil {
		t.Fatalf("OpenNext() first error = %v", err)
	}
	if _, err := source.OpenNext(context.Background()); err == nil {
		t.Fatal("OpenNext() second error = nil, want active-document error")
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	second, err := source.OpenNext(context.Background())
	if err != nil {
		t.Fatalf("OpenNext() after close error = %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("Close() second error = %v", err)
	}
}
