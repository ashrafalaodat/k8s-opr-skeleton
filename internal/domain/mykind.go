package domain

import "fmt"

// Condition captures high-level readiness information without k8s dependencies.
type Condition struct {
	Type    string
	Status  string
	Reason  string
	Message string
}

// MyKind represents a MyKind instance in business terms without Kubernetes dependencies.
type MyKind struct {
	Name      string
	Namespace string

	Generation int64

	Image    string
	Replicas int32
	Env      map[string]string

	AvailableReplicas int32
	Conditions        []Condition
}

// Validate checks if the MyKind has all required fields and valid values.
func (m *MyKind) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("name is required")
	}
	if m.Namespace == "" {
		return fmt.Errorf("namespace is required")
	}
	if m.Image == "" {
		return fmt.Errorf("image is required")
	}
	if m.Replicas < 0 {
		return fmt.Errorf("replicas must be >= 0")
	}
	return nil
}

// Equals compares two MyKind instances for equality.
func (m *MyKind) Equals(other *MyKind) bool {
	if other == nil {
		return false
	}

	if m.Name != other.Name ||
		m.Namespace != other.Namespace ||
		m.Generation != other.Generation ||
		m.Image != other.Image ||
		m.Replicas != other.Replicas ||
		m.AvailableReplicas != other.AvailableReplicas {
		return false
	}

	if len(m.Env) != len(other.Env) {
		return false
	}
	for k, v := range m.Env {
		if other.Env[k] != v {
			return false
		}
	}

	if len(m.Conditions) != len(other.Conditions) {
		return false
	}
	for i := range m.Conditions {
		if m.Conditions[i] != other.Conditions[i] {
			return false
		}
	}

	return true
}
