package security

import (
	"strings"
	"testing"
)

func TestSecretDoesNotExposeValue(t *testing.T) {
	secret := NewSecret("sk-live-secret")
	if !secret.Configured() {
		t.Fatal("expected configured secret")
	}
	if strings.Contains(secret.String(), "sk-live-secret") {
		t.Fatalf("secret leaked through String: %s", secret.String())
	}
	if secret.Reveal() != "sk-live-secret" {
		t.Fatal("Reveal returned wrong value")
	}
}
