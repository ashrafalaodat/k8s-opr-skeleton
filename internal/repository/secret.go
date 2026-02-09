package repository

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type secretRepository struct {
	client client.Client
}

func NewSecretRepository(c client.Client) SecretRepository {
	return &secretRepository{client: c}
}

func (r *secretRepository) Get(ctx context.Context, namespace, name string) (map[string][]byte, error) {
	secret := &corev1.Secret{ObjectMeta: v1.ObjectMeta{
		Namespace: namespace,
		Name:      name,
	}}
	if err := r.client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, secret); err != nil {
		return nil, err
	}
	return secret.Data, nil
}

func (r *secretRepository) Update(ctx context.Context, namespace, name string, data map[string][]byte) error {
	secret := &corev1.Secret{ObjectMeta: v1.ObjectMeta{
		Namespace: namespace,
		Name:      name,
	}}

	if err := r.client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, secret); err != nil {
		return err
	}
	secret.Data = data
	return r.client.Update(ctx, secret)
}
