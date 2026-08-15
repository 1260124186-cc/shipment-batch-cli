package store

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
)

type BatchDocumentSource interface {
	OpenNext(context.Context) (io.ReadCloser, error)
}

type FileBatchSource struct {
	mu       sync.Mutex
	paths    []string
	next     int
	openFile bool
}

func NewFileBatchSource(paths []string) *FileBatchSource {
	copiedPaths := make([]string, len(paths))
	copy(copiedPaths, paths)
	return &FileBatchSource{paths: copiedPaths}
}

func (s *FileBatchSource) OpenNext(ctx context.Context) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.openFile {
		return nil, fmt.Errorf("close the current batch document before opening another")
	}
	if s.next == len(s.paths) {
		return nil, io.EOF
	}

	file, err := os.Open(s.paths[s.next])
	if err != nil {
		return nil, fmt.Errorf("open batch document %q: %w", s.paths[s.next], err)
	}
	s.next++
	s.openFile = true
	return &trackedBatchReader{
		ReadCloser: file,
		release: func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.openFile = false
		},
	}, nil
}

type trackedBatchReader struct {
	io.ReadCloser
	once    sync.Once
	release func()
}

func (r *trackedBatchReader) Close() error {
	r.once.Do(func() {
		r.release()
	})
	return r.ReadCloser.Close()
}

func LoadBatches(ctx context.Context, source BatchDocumentSource) ([]domain.Batch, error) {
	batches := make([]domain.Batch, 0)
	for {
		reader, err := source.OpenNext(ctx)
		if err == io.EOF {
			return batches, nil
		}
		if err != nil {
			return nil, err
		}

		batch, decodeErr := DecodeBatch(reader)
		closeErr := reader.Close()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		batches = append(batches, batch)
	}
}
