// Package roku provides helpers for interacting with the Roku External Control Protocol.
package roku

import "time"

func exponentialBackoff(base time.Duration, factor float64, attempt int) time.Duration {
	delay := float64(base) * pow(factor, attempt)
	maxDelay := float64(2 * time.Second)
	if delay > maxDelay {
		delay = maxDelay
	}
	return time.Duration(delay)
}

func pow(base float64, exp int) float64 {
	result := 1.0
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}
