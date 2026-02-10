package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/mappers"
	ctrl "sigs.k8s.io/controller-runtime"
)

type myKindService struct{}

var (
	myKindServiceInstance *myKindService
	myKindOnce            sync.Once
)

func NewMyKindService() *myKindService {
	myKindOnce.Do(func() {
		myKindServiceInstance = &myKindService{}
	})
	return myKindServiceInstance
}

func (s *myKindService) Reconcile(ctx context.Context, mk *cr.MyKind) (ctrl.Result, error) {

	s.createGitRepo(ctx, mk)
	s.createPorchRepo(ctx, mk)
	return ctrl.Result{}, nil
}

func (s *myKindService) createPorchRepo(ctx context.Context, mykind *cr.MyKind) error {
	cdnMgr := NewConditionManager() // singulation
	domainMK, err := mappers.FromMyKindCRD(mykind, nil)
	if err != nil {
		return err
	}

	cdnMgr.Progressing("ex", "sample").Apply()

	// use domainMK here
	_ = domainMK

	return fmt.Errorf("not implemented")
}

func (s *myKindService) createGitRepo(ctx context.Context, mykind *cr.MyKind) error {
	domainMK, err := mappers.FromMyKindCRD(mykind, nil)
	if err != nil {
		return err
	}

	// use domainMK here
	_ = domainMK

	return fmt.Errorf("not implemented")
}

func (s *myKindService) deletePorchRepo(ctx context.Context, mykind *cr.MyKind) error {
	return fmt.Errorf("not implemented")
}

func (s *myKindService) deleteProchRepo(ctx context.Context, mykind *cr.MyKind) error {
	return fmt.Errorf("not implemented")
}

func (s *myKindService) pollEIC(ctx context.Context, mykind *cr.MyKind) (time.Duration, error) {
	return 0, fmt.Errorf("not implemented")
}
