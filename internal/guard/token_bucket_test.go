package guard

import (
	"testing"
	"time"
)

func TestTokenBucketRejectsBurstAboveLimit(t *testing.T) {
	bucket := NewTokenBucket(1, 2, time.Now())
	if !bucket.Allow(time.Now()) || !bucket.Allow(time.Now()) {
		t.Fatal("expected burst requests to pass")
	}
	if bucket.Allow(time.Now()) {
		t.Fatal("expected third immediate request to be rejected")
	}
	if !bucket.Allow(time.Now().Add(time.Second)) {
		t.Fatal("expected bucket to refill")
	}
}
