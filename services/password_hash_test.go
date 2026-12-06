package services

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

const plainPassword = "correct horse battery staple"

// Made by x/crypto v0.59.0 at DefaultCost: users registered before an upgrade must still sign in.
const hashFromCryptoV059 = "$2a$10$0iOvWVd9.R2Nndb4P.hxY.yiHkQFG8I6Gc.isIYbb3JjRZPvFSENi"

func TestStoredPasswordHashesStillVerify(t *testing.T) {
	if err := bcrypt.CompareHashAndPassword([]byte(hashFromCryptoV059), []byte(plainPassword)); err != nil {
		t.Fatalf("stored hash rejected the right password: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashFromCryptoV059), []byte("wrong password")); err == nil {
		t.Fatal("stored hash accepted the wrong password")
	}
}

func TestNewPasswordHashesKeepFormatAndVerify(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(hash), "$2a$10$") {
		t.Fatalf("hash format changed: %q", hash)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(plainPassword)); err != nil {
		t.Fatalf("new hash rejected the right password: %v", err)
	}
}
