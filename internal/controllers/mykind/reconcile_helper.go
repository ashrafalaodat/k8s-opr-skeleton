package mykind

import (
	"context"
	"time"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"

	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/config"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/repository"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/service"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Services holds all service dependencies for the OCloud controller
type Services struct {
	ConditionMgr  service.ConditionManager
	MyKindService service.MyKindService
	FinalizerSvc  *service.FinalizerService
	MyKindRepo    repository.MyKindRepository
}

// NewServices creates all service dependencies
func NewReconcilerServices(client client.Client, cfg config.ReconcilerConfig) *Services {
	// Create repositories
	myKindRepo := repository.NewMyKindRepository(client)
	// secretRepo := repository.NewSecretRepository(client)

	// Create services
	return &Services{
		ConditionMgr:  service.NewConditionManager(),
		MyKindService: service.NewMyKindService(),
		FinalizerSvc:  service.NewFinalizerService(client),
		MyKindRepo:    myKindRepo,
	}
}

// ReconcileHelper provides helper methods using the new service layer
type ReconcileHelper struct {
	services *Services
}

func NewReconcileHelper(services *Services) *ReconcileHelper {
	return &ReconcileHelper{services: services}
}

// CreateGitRepo creates the git repo
func (h *ReconcileHelper) CreateGitRepo(ctx context.Context, mykind *cr.MyKind) error {
	return h.services.MyKindService.CreateGitRepo(ctx, mykind, h.services.ConditionMgr)
}

// CreatePorchRepo creates porch repo
func (h *ReconcileHelper) CreatePorchRepo(ctx context.Context, mykind *cr.MyKind) error {
	return h.services.MyKindService.CreatePorchRepo(ctx, mykind, h.services.ConditionMgr)
}

// GetMonitorInterval returns the monitoring interval
func (h *ReconcileHelper) GetMonitorInterval() time.Duration {
	return 5 * time.Minute // From config
}

// GetHTTPTimeout returns the HTTP timeout
func (h *ReconcileHelper) GetHTTPTimeout() time.Duration {
	return 10 * time.Second // From config
}

// GetAPIVersion returns the API version
func (h *ReconcileHelper) GetAPIVersion() string {
	return "v1"
}
