package service

import (
	"context"
	"sync"

	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/clients"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

type finalizerService struct {
	client client.Client
}

const finalizer = "mykind.finalizers.example.com"

var (
	finalizerInstance *finalizerService
	finalizerOnce     sync.Once
)

func NewFinalizerService() *finalizerService {
	finalizerOnce.Do(func() {
		finalizerInstance = &finalizerService{
			client: clients.ManagerClient(),
		}
	})

	return finalizerInstance
}

func (r *finalizerService) AddFinalizer(ctx context.Context, obj client.Object) error {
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

func (r *finalizerService) RemoveFinalizer(ctx context.Context, obj client.Object) error {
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
