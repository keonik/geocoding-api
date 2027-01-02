package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
)

const minJWTSecretBytes = 32

var placeholderJWTSecretHashes = map[string]bool{
	"786f41b2fc512256f880c00c9cab0dce13ac84eab54f8e0a665869136af5bb5e": true,
	"0d356ede0ba49981912e357d2b5ef4a870a721fd186a5b0881e7425f08b68e13": true,
	"9a18c39d3df5deb9a500df49e077086824ad61197563ec51c4bff58a2f910221": true,
}

func JWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is not set; generate one with: openssl rand -hex 32")
	}
	sum := sha256.Sum256([]byte(secret))
	if placeholderJWTSecretHashes[hex.EncodeToString(sum[:])] {
		return nil, errors.New("JWT_SECRET is a known placeholder; generate one with: openssl rand -hex 32")
	}
	if len(secret) < minJWTSecretBytes {
		return nil, fmt.Errorf("JWT_SECRET must be at least %d bytes; generate one with: openssl rand -hex 32", minJWTSecretBytes)
	}
	return []byte(secret), nil
}
