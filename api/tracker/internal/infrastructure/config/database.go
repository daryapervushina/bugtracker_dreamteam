package config

import (
	"net"
	"net/url"
	"strconv"
)

func (d Database) URL(password string) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, password),
		Host:   net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:   "/" + d.Name,
	}
	u.RawQuery = url.Values{"sslmode": []string{d.SSLMode}}.Encode()

	return u.String()
}
