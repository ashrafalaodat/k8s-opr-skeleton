package mykind

import (
	"context"

	appv1 "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// MyKindReconciler reconciles MyKind resources to backing Deployments.
type MyKindReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Services *Services // Service layer integration
}

// Reconcile ensures that every MyKind resource has a matching Deployment.
func (r *MyKindReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	var cr *appv1.MyKind
	if err := r.Get(ctx, req.NamespacedName, cr); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	r.Services.FinalizerSvc.AddFinalizer(ctx, cr)
	defer r.Services.FinalizerSvc.RemoveFinalizer(ctx, cr)

	r.handleCreations(ctx, cr)

	// r.Services.ConditionMgr.ReconcilingCompleted().Apply()
	// etc ect
	return ctrl.Result{}, nil
}

// SetupWithManager wires the controller into controller-runtime.
func (r *MyKindReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appv1.MyKind{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}

func (r *MyKindReconciler) handleCreations(ctx context.Context, mykind *cr.MyKind) {
	r.Services.MyKindService.CreateGitRepo(ctx, mykind, r.Services.ConditionMgr)
}

// etc etc
