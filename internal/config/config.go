package config

import "time"

// ReconcilerConfig holds all configuration for the operator reconcilers
type ReconcilerConfig struct {
	Timeout        TimeoutConfig
	Requeue        RequeueConfig
	HTTPClient     HTTPClientConfig
	CircuitBreaker CircuitBreakerConfig
}

// TimeoutConfig holds timeout values for various operations
type TimeoutConfig struct {
	Reconciliation time.Duration
	HTTPRequest    time.Duration
	StatusUpdate   time.Duration
}

// RequeueConfig holds requeue interval values
type RequeueConfig struct {
	Default           time.Duration
	Polling           time.Duration
	Error             time.Duration
	MaxBackoff        time.Duration
	BackoffMultiplier float64
}

// HTTPClientConfig holds HTTP client configuration
type HTTPClientConfig struct {
	Timeout             time.Duration
	MaxIdleConns        int
	MaxConnsPerHost     int
	IdleConnTimeout     time.Duration
	TLSHandshakeTimeout time.Duration
}

// CircuitBreakerConfig holds circuit breaker configuration
type CircuitBreakerConfig struct {
	MaxFailures  int
	ResetTimeout time.Duration
}

// DefaultConfig returns the default configuration for the operator
func DefaultConfig() ReconcilerConfig {
	return ReconcilerConfig{
		Timeout: TimeoutConfig{
			Reconciliation: 5 * time.Minute,
			HTTPRequest:    30 * time.Second,
			StatusUpdate:   10 * time.Second,
		},
		Requeue: RequeueConfig{
			Default:           1 * time.Minute,
			Polling:           30 * time.Second,
			Error:             30 * time.Second,
			MaxBackoff:        5 * time.Minute,
			BackoffMultiplier: 2.0,
		},
		HTTPClient: HTTPClientConfig{
			Timeout:             30 * time.Second,
			MaxIdleConns:        100,
			MaxConnsPerHost:     10,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		},
		CircuitBreaker: CircuitBreakerConfig{
			MaxFailures:  5,
			ResetTimeout: 60 * time.Second,
		},
	}
}
