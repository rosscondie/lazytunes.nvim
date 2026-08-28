package spotify

import (
	"testing"
)

func TestChallengeKnownVector(t *testing.T) {
	// RFC 7636 known answer: this verifier MUST give this challenge via S256
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	want := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"

	got := challenge(verifier)
	if got != want {
		t.Fatalf("challenge mismatch got %q want %q", got, want)
	}
}
