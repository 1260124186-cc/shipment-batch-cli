package service

import (
	"context"
	"fmt"

	"github.com/1260124186-cc/shipment-batch-cli/internal/domain"
)

type ManifestStore interface {
	Save(context.Context, domain.Manifest) error
	List(context.Context) ([]domain.Manifest, error)
	Replace(context.Context, []domain.Manifest) error
}

type Planner struct {
	store ManifestStore
}

func NewPlanner(store ManifestStore) *Planner {
	return &Planner{store: store}
}

func (p *Planner) BuildAndStore(ctx context.Context, batch domain.Batch) ([]domain.Manifest, error) {
	if err := domain.ValidateBatch(batch); err != nil {
		return nil, err
	}

	manifests := make([]domain.Manifest, 0, len(batch.Shipments))
	for _, shipment := range batch.Shipments {
		manifest, err := domain.NewManifest(shipment)
		if err != nil {
			return nil, fmt.Errorf("build manifest for %q: %w", shipment.ID, err)
		}
		manifests = append(manifests, manifest)
	}
	if err := p.store.Replace(context.Background(), manifests); err != nil {
		return nil, fmt.Errorf("store batch %q: %w", batch.ID, err)
	}
	return manifests, nil
}
