package repository

import "testing"

func TestVectorLiteral(t *testing.T) {
	got := vectorLiteral([]float32{0.1, -0.25, 1})
	if got != "[0.1,-0.25,1]" {
		t.Fatalf("unexpected vector literal: %s", got)
	}
}
