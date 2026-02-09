package service

import (
	"context"
	"time"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
)

// MyKindService handles MyKind business logic
type MyKindService interface {
	CreatePorchRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error
	CreateGitRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error
	DeleteProchRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error
	PollEIC(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) (time.Duration, error)
	//Reconcile(ctx context.Context, mykind *domain.MyKind, condMgr ConditionManager) error
}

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
