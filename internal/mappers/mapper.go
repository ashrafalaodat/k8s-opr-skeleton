package mappers

import (
	"fmt"

	api "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/domain"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FromMyKindCRD converts a MyKind CRD to a domain model.
func FromMyKindCRD(crd *api.MyKind, _ map[string][]byte) (*domain.MyKind, error) {
	if crd == nil {
		return nil, fmt.Errorf("CRD cannot be nil")
	}

	replicas := int32(1)
	if crd.Spec.Replicas != nil {
		replicas = *crd.Spec.Replicas
	}

	env := make(map[string]string, len(crd.Spec.Env))
	for k, v := range crd.Spec.Env {
		env[k] = v
	}

	conditions := make([]domain.Condition, 0, len(crd.Status.Conditions))
	for _, cond := range crd.Status.Conditions {
		conditions = append(conditions, domain.Condition{
			Type:    cond.Type,
			Status:  string(cond.Status),
			Reason:  cond.Reason,
			Message: cond.Message,
		})
	}

	mk := &domain.MyKind{
		Name:              crd.Name,
		Namespace:         crd.Namespace,
		Generation:        crd.Generation,
		Image:             crd.Spec.Image,
		Replicas:          replicas,
		Env:               env,
		AvailableReplicas: crd.Status.AvailableReplicas,
		Conditions:        conditions,
	}

	return mk, nil
}

// ToMyKindCRD converts a domain model back into a MyKind CRD.
// Note: Only fields managed by the domain model are updated.
func ToMyKindCRD(mk *domain.MyKind, crd *api.MyKind) error {
	if mk == nil {
		return fmt.Errorf("domain model cannot be nil")
	}
	if crd == nil {
		return fmt.Errorf("CRD cannot be nil")
	}

	crd.Spec.Image = mk.Image
	replicas := mk.Replicas
	crd.Spec.Replicas = &replicas
	if len(mk.Env) == 0 {
		crd.Spec.Env = nil
	} else {
		if crd.Spec.Env == nil {
			crd.Spec.Env = make(map[string]string, len(mk.Env))
		}
		for k := range crd.Spec.Env {
			delete(crd.Spec.Env, k)
		}
		for k, v := range mk.Env {
			crd.Spec.Env[k] = v
		}
	}

	crd.Status.AvailableReplicas = mk.AvailableReplicas
	crd.Status.Conditions = make([]metav1.Condition, 0, len(mk.Conditions))
	for _, cond := range mk.Conditions {
		crd.Status.Conditions = append(crd.Status.Conditions, metav1.Condition{
			Type:               cond.Type,
			Status:             metav1.ConditionStatus(cond.Status),
			Reason:             cond.Reason,
			Message:            cond.Message,
			ObservedGeneration: crd.Generation,
			LastTransitionTime: metav1.Now(),
		})
	}

	return nil
}
