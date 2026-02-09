package service

import (
	"crypto/tls"
	"net/http"
	"os"

	"github.com/ashrafalaodat/k8s-opr-skeleton/internal/config"
)

// NewHTTPClient creates a configured HTTP client
func NewHTTPClient(cfg config.HTTPClientConfig) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        cfg.MaxIdleConns,
		MaxConnsPerHost:     cfg.MaxConnsPerHost,
		IdleConnTimeout:     cfg.IdleConnTimeout,
		TLSHandshakeTimeout: cfg.TLSHandshakeTimeout,
	}

	// Configure TLS from environment variables
	if tlsConfig := configureTLS(); tlsConfig != nil {
		transport.TLSClientConfig = tlsConfig
	}

	return &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
	}
}

// configureTLS reads TLS configuration from environment variables
func configureTLS() *tls.Config {
	// Check if TLS should be disabled (for testing)
	if os.Getenv("DISABLE_TLS_VERIFY") == "true" {
		return &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	// Additional TLS configuration can be added here
	// (e.g., loading client certificates from env vars)
	return nil
}
