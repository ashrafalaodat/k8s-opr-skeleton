package clients

import (
	"fmt"
	"sync"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

var (
	managerClient client.Client
	mu            sync.RWMutex
)

// ConfigureManagerClient registers the shared controller-runtime client.
func ConfigureManagerClient(c client.Client) {
	mu.Lock()
	defer mu.Unlock()
	managerClient = c
}

// ManagerClient returns the configured manager client or panics if unset.
func ManagerClient() client.Client {
	mu.RLock()
	defer mu.RUnlock()
	if managerClient == nil {
		panic(fmt.Sprintf("manager client not configured"))
	}
	return managerClient
}
