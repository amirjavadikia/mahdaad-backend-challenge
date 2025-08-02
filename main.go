package main

import (
	"errors"
	"fmt"
	"time"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var requestCounter int

func sendSMS(recipient, message string) error {
	requestCounter++
	fmt.Printf("Attempting to send SMS (request #%d)... ", requestCounter)

	if requestCounter <= 5 || (requestCounter > 7 && requestCounter <= 10) {
		fmt.Println("failed. ❌")
		return errors.New("SMS service is unavailable")
	}

	fmt.Println("successful. ✅")
	return nil
}

type CircuitBreaker struct {
	state         State
	failureCount  int
	lastErrorTime time.Time
	successCount  int

	failureThreshold int
	resetTimeout     time.Duration
	successThreshold int
}

func NewCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{
		state:            StateClosed,
		failureThreshold: 3,
		resetTimeout:     5 * time.Second,
		successThreshold: 2,
	}
}

func (cb *CircuitBreaker) Execute(operation func() error) error {
	switch cb.state {
	case StateOpen:
		if time.Since(cb.lastErrorTime) > cb.resetTimeout {
			cb.state = StateHalfOpen
			fmt.Println("Circuit breaker is now HALF-OPEN. Permitting a test request.")
		} else {
			return errors.New("circuit breaker is open, refusing to send request")
		}
		fallthrough

	case StateHalfOpen:
		err := operation()
		if err != nil {
			fmt.Println("Test request failed. Re-opening circuit.")
			cb.state = StateOpen
			cb.lastErrorTime = time.Now()
			return err
		}
		cb.successCount++
		if cb.successCount >= cb.successThreshold {
			cb.reset()
			fmt.Println("Test requests successful. Circuit breaker is now CLOSED.")
		}
		return nil

	case StateClosed:
		err := operation()
		if err != nil {
			cb.failureCount++
			if cb.failureCount >= cb.failureThreshold {
				cb.state = StateOpen
				cb.lastErrorTime = time.Now()
				fmt.Printf("Failure threshold reached. Circuit breaker is now OPEN for %s.\n", cb.resetTimeout)
			}
			return err
		}
		cb.resetFailures()
		return nil
	}
	return errors.New("unhandled circuit breaker state")
}

func (cb *CircuitBreaker) reset() {
	cb.state = StateClosed
	cb.failureCount = 0
	cb.successCount = 0
}

func (cb *CircuitBreaker) resetFailures() {
	cb.failureCount = 0
}

func main() {
	cb := NewCircuitBreaker()

	for i := 1; i <= 15; i++ {
		fmt.Printf("\n--- Main Loop Iteration #%d ---\n", i)

		op := func() error {
			return sendSMS("123456", "Hello World")
		}

		err := cb.Execute(op)
		if err != nil {
			fmt.Printf("  Error received: %v\n", err)
		} else {
			fmt.Println("  Operation successful.")
		}

		time.Sleep(1 * time.Second)

		if i == 10 {
			fmt.Println("\n--- Waiting for breaker timeout... ---")
			time.Sleep(cb.resetTimeout)
		}
	}
}
