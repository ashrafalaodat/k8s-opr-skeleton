package service

import (
	"context"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	ctrl "sigs.k8s.io/controller-runtime"
)

// ConditionManager interface for condition updates
type ConditionManager interface {
	AwaitExternalAPICall(msg string) ConditionManager
	ExternalCallFailed(reason string, err error) ConditionManager
	ExternalCallSucceeded(reason string) ConditionManager
	Progressing(reason, msg string) ConditionManager
	ReadyTrue() ConditionManager
	ReadyFalse(reason, msg string) ConditionManager
	StalledTrue(reason, msg string) ConditionManager
	StalledFalse(reason, msg string) ConditionManager
	ReconcilingCompleted() ConditionManager
	ProvisioningFalse(reason, msg string) ConditionManager
	Apply()
	Persist(ctx context.Context) error
}

type Reconciler interface {
	Reconcile(ctx context.Context, mykind *cr.MyKind) (ctrl.Result, error)
}
