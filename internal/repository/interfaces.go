package repository

import (
	"context"

	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/domain"
)

// MyKindRepository defines operations for managing MyKind resources
type MyKindRepository interface {
	// Get retrieves a MyKind by namespace and name
	Get(ctx context.Context, namespace, name string) (*domain.MyKind, error)

	// Update updates the spec of a MyKind
	Update(ctx context.Context, pr *domain.MyKind) error

	// UpdateStatus updates only the status of a MyKind
	UpdateStatus(ctx context.Context, pr *domain.MyKind) error

	// Delete deletes a MyKind
	Delete(ctx context.Context, namespace, name string) error

	// List retrieves all MyKinds in a namespace
	List(ctx context.Context, namespace string) ([]*domain.MyKind, error)
}

// SecretRepository defines operations for managing Secret resources
type SecretRepository interface {
	// Get retrieves a Secret by namespace and name
	Get(ctx context.Context, namespace, name string) (map[string][]byte, error)

	// Update updates a Secret
	Update(ctx context.Context, namespace, name string, data map[string][]byte) error
}
