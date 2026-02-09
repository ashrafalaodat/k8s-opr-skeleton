package service

import (
	"context"
	"sync"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

type FinalizerService struct {
	client client.Client
}

const finalizer = "mykind.finalizers.example.com"

var (
	finalizerInstance *FinalizerService
	once              sync.Once
)

func NewFinalizerService(c client.Client) *FinalizerService {
	once.Do(func() {
		finalizerInstance = &FinalizerService{
			client: c,
		}
	})
	return finalizerInstance
}

func (r *FinalizerService) AddFinalizer(ctx context.Context, obj client.Object) error {
	if err := r.client.Get(
		ctx,
		types.NamespacedName{
			Namespace: obj.GetNamespace(),
			Name:      obj.GetName(),
		},
		obj,
	); err != nil {
		return err
	}

	if controllerutil.AddFinalizer(obj, finalizer) {
		return r.client.Update(ctx, obj)
	}
	return nil
}

func (r *FinalizerService) RemoveFinalizer(ctx context.Context, obj client.Object) error {
	if err := r.client.Get(
		ctx,
		types.NamespacedName{
			Namespace: obj.GetNamespace(),
			Name:      obj.GetName(),
		},
		obj,
	); err != nil {
		return err
	}

	if controllerutil.RemoveFinalizer(obj, finalizer) {
		return r.client.Update(ctx, obj)
	}
	return nil
}
