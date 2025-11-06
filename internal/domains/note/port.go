package note

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, n *Note) error
	// FindByID(ctx context.Context, id string) (*Note, error)
	// Update(ctx context.Context, n *Note) error
	// Delete(ctx context.Context, id string) error
	// List(ctx context.Context) ([]Note, error)
}
