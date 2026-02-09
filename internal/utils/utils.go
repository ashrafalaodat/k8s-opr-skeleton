package utils

import (
	"fmt"
	"time"
)

func RetryWithBackoff(operation func() error, maxRetries int, initialDelay time.Duration) error {
	delay := initialDelay
	for i := 0; i < maxRetries; i++ {
		err := operation()
		if err == nil {
			return nil
		}
		time.Sleep(delay)
		delay *= 2 // Exponential backoff
	}
	return fmt.Errorf("operation failed after %d retries", maxRetries)
}
