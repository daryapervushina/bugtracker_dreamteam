package security

import "fmt"

type Security struct {
	key   []byte
	dummy string
}

func New(secret string) (*Security, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must contain at least 32 bytes")
	}

	s := &Security{key: []byte(secret)}

	var e error
	s.dummy, e = s.HashPassword("dummy-password-for-timing")

	return s, e
}
