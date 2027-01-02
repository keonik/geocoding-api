package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"geocoding-api/models"
)

func setGeneratedJWTSecret(t *testing.T) []byte {
	t.Helper()
	secret := randomHex(t, 32)
	t.Setenv("JWT_SECRET", secret)
	return []byte(secret)
}

func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func TestJWTSecretIsRequiredAndNeverDefaulted(t *testing.T) {
	for name, tc := range map[string]struct {
		value string
		ok    bool
	}{
		"missing":          {"", false},
		"31 bytes":         {strings.Repeat("a", 31), false},
		"32 bytes":         {strings.Repeat("a", 32), true},
		"generated 64 hex": {randomHex(t, 32), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("JWT_SECRET", tc.value)
			if _, err := JWTSecret(); (err == nil) != tc.ok {
				t.Fatalf("JWTSecret() error = %v, want ok = %v", err, tc.ok)
			}
			token, err := Auth.GenerateJWT(&models.User{ID: 1})
			if (err == nil) != tc.ok {
				t.Fatalf("GenerateJWT() error = %v, want ok = %v", err, tc.ok)
			}
			if _, err := Auth.ValidateJWT(token); (err == nil) != tc.ok {
				t.Fatalf("ValidateJWT() error = %v, want ok = %v", err, tc.ok)
			}
		})
	}
}

func TestPlaceholderJWTSecretIsRejectedHoweverLong(t *testing.T) {
	placeholder := string(setGeneratedJWTSecret(t))
	sum := sha256.Sum256([]byte(placeholder))
	key := hex.EncodeToString(sum[:])
	placeholderJWTSecretHashes[key] = true
	t.Cleanup(func() { delete(placeholderJWTSecretHashes, key) })

	if _, err := JWTSecret(); err == nil {
		t.Fatal("a placeholder secret was accepted")
	}
}
