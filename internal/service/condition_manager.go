package service

import (
	"context"
	"fmt"
	"sync"
)

// conditionManager is a placeholder implementation of ConditionManager.
type conditionManager struct{}

var (
	conditionManagerInstance *conditionManager
	conditionManagerOnce     sync.Once
)

func NewConditionManager() *conditionManager {
	conditionManagerOnce.Do(func() {
		conditionManagerInstance = &conditionManager{}
	})

	return conditionManagerInstance
}

func (c *conditionManager) AwaitExternalAPICall(string) ConditionManager      { return c }
func (c *conditionManager) ExternalCallFailed(string, error) ConditionManager { return c }
func (c *conditionManager) ExternalCallSucceeded(string) ConditionManager     { return c }
func (c *conditionManager) Progressing(string, string) ConditionManager       { return c }
func (c *conditionManager) ReadyTrue() ConditionManager                       { return c }
func (c *conditionManager) ReadyFalse(string, string) ConditionManager        { return c }
func (c *conditionManager) StalledTrue(string, string) ConditionManager       { return c }
func (c *conditionManager) StalledFalse(string, string) ConditionManager      { return c }
func (c *conditionManager) ReconcilingCompleted() ConditionManager            { return c }
func (c *conditionManager) ProvisioningFalse(string, string) ConditionManager { return c }
func (c *conditionManager) Apply()                                            {}
func (c *conditionManager) Persist(context.Context) error                     { return fmt.Errorf("not implemented") }
