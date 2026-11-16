package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

func (s *Security) NewRefresh() (string, error) {
	b := make([]byte, 32)
	_, e := rand.Read(b)

	return base64.RawURLEncoding.EncodeToString(b), e
}

func (s *Security) HashRefresh(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}
