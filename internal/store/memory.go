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
	// 深拷贝货品明细切片，断开与外部清单底层数组的共享，保证已存记录稳定
	items := make([]domain.LineItem, len(manifest.Items))
	copy(items, manifest.Items)
	manifest.Items = items
	return manifest
}
