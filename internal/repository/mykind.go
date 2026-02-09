package repository

import (
	"context"
	"fmt"

	api "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/domain"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/mappers"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type myKindRepository struct {
	client client.Client
}

func NewMyKindRepository(c client.Client) MyKindRepository {
	return &myKindRepository{client: c}
}

func (r *myKindRepository) Get(ctx context.Context, namespace, name string) (*domain.MyKind, error) {
	crd := &api.MyKind{}
	if err := r.client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, crd); err != nil {
		return nil, err
	}
	return mappers.FromMyKindCRD(crd, nil)
}

func (r *myKindRepository) Update(ctx context.Context, mk *domain.MyKind) error {
	crd := &api.MyKind{}
	if err := r.client.Get(ctx, types.NamespacedName{Namespace: mk.Namespace, Name: mk.Name}, crd); err != nil {
		return err
	}
	if err := mappers.ToMyKindCRD(mk, crd); err != nil {
		return err
	}
	return r.client.Update(ctx, crd)
}

func (r *myKindRepository) UpdateStatus(ctx context.Context, mk *domain.MyKind) error {
	crd := &api.MyKind{}
	if err := r.client.Get(ctx, types.NamespacedName{Namespace: mk.Namespace, Name: mk.Name}, crd); err != nil {
		return err
	}
	if err := mappers.ToMyKindCRD(mk, crd); err != nil {
		return err
	}
	return r.client.Status().Update(ctx, crd)
}

func (r *myKindRepository) Delete(ctx context.Context, namespace, name string) error {
	crd := &api.MyKind{}
	crd.Namespace = namespace
	crd.Name = name
	return r.client.Delete(ctx, crd)
}

func (r *myKindRepository) List(ctx context.Context, namespace string) ([]*domain.MyKind, error) {
	list := &api.MyKindList{}
	if err := r.client.List(ctx, list, client.InNamespace(namespace)); err != nil {
		return nil, err
	}

	result := make([]*domain.MyKind, 0, len(list.Items))
	for i := range list.Items {
		mk, err := mappers.FromMyKindCRD(&list.Items[i], nil)
		if err != nil {
			return nil, fmt.Errorf("failed to convert item %s: %w", list.Items[i].Name, err)
		}
		result = append(result, mk)
	}
	return result, nil
}
