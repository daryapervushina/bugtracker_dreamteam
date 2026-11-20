package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

func (f File) validate() error {
	if f.Service != "notifications" {
		return fmt.Errorf("service must be notifications")
	}
	if _, _, err := net.SplitHostPort(f.HTTP.InternalAddress); err != nil {
		return fmt.Errorf("http.internal_address must be host:port")
	}
	if f.Services.Timeout == "" {
		return fmt.Errorf("services.timeout is required")
	}
	for _, endpoint := range []string{f.Services.Auth, f.Services.Tracker, f.Services.Notifications} {
		if endpoint == "" {
			continue
		}
		u, e := url.Parse(endpoint)
		if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
			return fmt.Errorf("invalid internal service URL")
		}
	}
	if f.Service == "tracker" && (f.Services.Auth == "" || f.Services.Notifications == "" || f.Outbox.PollInterval == "" || f.Outbox.RetryMax == "") {
		return fmt.Errorf("tracker service endpoints and outbox settings are required")
	}
	if f.Service == "notifications" && (f.Services.Auth == "" || f.Services.Tracker == "" || f.HTTP.Heartbeat == "") {
		return fmt.Errorf("notification service endpoints and heartbeat are required")
	}

	if f.HTTP.AuthRequestsPerMinute < 1 || f.HTTP.AuthRequestsPerMinute > 1000 {
		return fmt.Errorf("http.auth_requests_per_minute must be between 1 and 1000")
	}

	_, port, err := net.SplitHostPort(f.HTTP.Address)
	if err != nil {
		return fmt.Errorf("http.address must be host:port")
	}

	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("invalid http.address port")
	}

	if len(f.HTTP.Origins) == 0 {
		return fmt.Errorf("http.origins must not be empty")
	}

	for _, origin := range f.HTTP.Origins {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("invalid http.origins entry")
		}
	}

	for _, prefix := range f.HTTP.TrustedProxyCIDRs {
		if _, err := netip.ParsePrefix(prefix); err != nil {
			return fmt.Errorf("invalid http.trusted_proxy_cidrs entry")
		}
	}

	if strings.TrimSpace(f.Database.Host) == "" || strings.TrimSpace(f.Database.User) == "" || strings.TrimSpace(f.Database.Name) == "" {
		return fmt.Errorf("database.host, user and name are required")
	}

	if f.Database.Port < 1 || f.Database.Port > 65535 {
		return fmt.Errorf("invalid database.port")
	}

	if f.Database.MaxConnections < 4 || f.Database.MaxConnections > 200 {
		return fmt.Errorf("database.max_connections must be between 4 and 200")
	}

	switch f.Database.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return fmt.Errorf("invalid database.ssl_mode")
	}

	if f.Service != "tracker" {
		return nil
	}
	u, err := url.Parse(f.S3.Endpoint)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("s3.endpoint must be an HTTP(S) URL without credentials")
	}

	if strings.TrimSpace(f.S3.Region) == "" || strings.TrimSpace(f.S3.Bucket) == "" {
		return fmt.Errorf("s3.region and bucket are required")
	}

	return nil
}
