package guard

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSemaphoreLimitsConcurrency(t *testing.T) {
	sem := NewSemaphore(1)
	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := sem.Acquire(ctx); err == nil {
		t.Fatal("expected second acquire to time out")
	}
	sem.Release()
	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatalf("expected acquire after release: %v", err)
	}
	sem.Release()
}

func TestCircuitBreakerOpensAndRecovers(t *testing.T) {
	breaker := NewCircuitBreaker(2, 10*time.Millisecond)
	if !breaker.Allow() {
		t.Fatal("circuit should start closed")
	}
	breaker.Failure()
	if !breaker.Allow() {
		t.Fatal("circuit should remain closed after one failure")
	}
	breaker.Failure()
	if breaker.Allow() {
		t.Fatal("circuit should open after threshold")
	}
	time.Sleep(15 * time.Millisecond)
	if !breaker.Allow() {
		t.Fatal("circuit should allow a probe after cooldown")
	}
}

func TestRetryStopsAfterSuccess(t *testing.T) {
	attempts := 0
	err := Retry(context.Background(), 3, time.Millisecond, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary")
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}
