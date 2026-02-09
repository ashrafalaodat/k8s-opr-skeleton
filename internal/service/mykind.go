package service

import (
	"context"
	"fmt"
	"time"

	cr "github.com/ashrafalaodat/k8s-opr-skeleton/api/v1"
	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/mappers"
)

type myKindService struct{}

func NewMyKindService() MyKindService {
	return &myKindService{}
}

func (s *myKindService) CreatePorchRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error {
	domainMK, err := mappers.FromMyKindCRD(mykind, nil)
	if err != nil {
		return err
	}

	// use domainMK here
	_ = domainMK

	return fmt.Errorf("not implemented")
}

func (s *myKindService) CreateGitRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error {
	domainMK, err := mappers.FromMyKindCRD(mykind, nil)
	if err != nil {
		return err
	}

	// use domainMK here
	_ = domainMK

	return fmt.Errorf("not implemented")
}

func (s *myKindService) DeletePorchRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error {
	return fmt.Errorf("not implemented")
}

func (s *myKindService) DeleteProchRepo(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) error {
	return fmt.Errorf("not implemented")
}

func (s *myKindService) PollEIC(ctx context.Context, mykind *cr.MyKind, condMgr ConditionManager) (time.Duration, error) {
	return 0, fmt.Errorf("not implemented")
}
