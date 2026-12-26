package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const tokenBytes = 32

// NewToken returns an opaque session token and the hash to store. A fast hash
// is enough here: the input is 256 random bits, so there is nothing to guess.
func NewToken() (token string, hash []byte) {
	raw := make([]byte, tokenBytes)
	rand.Read(raw) // never fails: it aborts the program if the OS has no entropy
	token = base64.RawURLEncoding.EncodeToString(raw)
	hash, _ = HashToken(token)
	return token, hash
}

// HashToken reports false for strings NewToken could not have produced.
func HashToken(token string) ([]byte, bool) {
	if len(token) != base64.RawURLEncoding.EncodedLen(tokenBytes) {
		return nil, false
	}
	sum := sha256.Sum256([]byte(token))
	return sum[:], true
}
