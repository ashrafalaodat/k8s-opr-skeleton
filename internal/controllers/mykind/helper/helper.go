package helper

import (
	"context"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/config"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/service"
	ctrl "sigs.k8s.io/controller-runtime"
)

// Helper.
type Helper struct {
	reconcilers []service.Reconciler
	cfg         config.ReconcilerConfig
}

// New builds the helper a conatiner of the services "reconcilers"
// can be removed and the logic moved to the main reconcile class
func New(cfg config.ReconcilerConfig) *Helper {
	// create services (all implement service.Reconciler)
	myKindSvc := service.NewMyKindService()

	// cleanupSvc := service.NewCleanupService()
	// etc etc

	return &Helper{
		cfg: cfg,
		reconcilers: []service.Reconciler{
			myKindSvc,
			// cleanupSvc,
		},
	}
}

func (h *Helper) Reconcile(ctx context.Context, mk *cr.MyKind) (ctrl.Result, error) {
	var finalResult ctrl.Result

	// Finalizer
	service.NewFinalizerService().AddFinalizer(ctx, mk)
	defer service.NewFinalizerService().RemoveFinalizer(ctx, mk)

	// Reconcile in the service.. hidden because of the interface usage
	for _, r := range h.reconcilers {
		res, err := r.Reconcile(ctx, mk)
		if err != nil {
			return ctrl.Result{}, err
		}

		// merge results if needed
		if res.Requeue || res.RequeueAfter > 0 {
			finalResult = res
		}
	}

	return finalResult, nil
}
