package auth

import "testing"

// A hash in the stored format, computed independently of this package, must keep verifying.
func TestVerifyStoredHash(t *testing.T) {
	const stored = "pbkdf2_sha256$1000$MDEyMzQ1Njc4OWFiY2RlZg$BVALGMmC/K/8ELErc5VgJxyPFApArIZRCQsqjEgZWJ4"
	if !VerifyPassword(stored, "correct horse battery") {
		t.Fatal("stored hash no longer verifies")
	}
	if VerifyPassword(stored, "wrong horse battery") {
		t.Fatal("wrong password accepted")
	}
}
