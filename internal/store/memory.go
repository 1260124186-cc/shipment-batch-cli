package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
)

type MemoryManifestStore struct {
	mu        sync.Mutex
	manifests []domain.Manifest
}

func NewMemoryManifestStore() *MemoryManifestStore {
	return &MemoryManifestStore{}
}

func (s *MemoryManifestStore) Save(ctx context.Context, manifest domain.Manifest) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.manifests = append(s.manifests, cloneManifest(manifest))
	return nil
}

func (s *MemoryManifestStore) List(ctx context.Context) ([]domain.Manifest, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	manifests := make([]domain.Manifest, len(s.manifests))
	for i, manifest := range s.manifests {
		manifests[i] = cloneManifest(manifest)
	}
	return manifests, nil
}

func (s *MemoryManifestStore) Replace(ctx context.Context, manifests []domain.Manifest) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.manifests = make([]domain.Manifest, len(manifests))
	for i, manifest := range manifests {
		if manifest.ShipmentID == "" {
			return fmt.Errorf("manifest at index %d has no shipment id", i)
		}
		s.manifests[i] = cloneManifest(manifest)
	}
	return nil
}

func cloneManifest(manifest domain.Manifest) domain.Manifest {
	clone := manifest
	clone.Items = make([]domain.LineItem, len(manifest.Items))
	copy(clone.Items, manifest.Items)
	return clone
}
