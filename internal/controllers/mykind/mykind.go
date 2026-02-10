package mykind

import (
	"context"

	appv1 "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	helper "github.com/ashrafalaodat/k8s-opr-skeleton/internal/controllers/mykind/helper"
	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// MyKindReconciler reconciles MyKind resources to backing Deployments.
type MyKindReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
	Helper *helper.Helper
}

// Reconcile ensures that every MyKind resource has a matching Deployment.
func (r *MyKindReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	var mk appv1.MyKind
	if err := r.Get(ctx, req.NamespacedName, &mk); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if r.Helper == nil {
		return ctrl.Result{}, nil
	}

	return r.Helper.Reconcile(ctx, &mk)
}

// SetupWithManager wires the controller into controller-runtime.
func (r *MyKindReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appv1.MyKind{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}
