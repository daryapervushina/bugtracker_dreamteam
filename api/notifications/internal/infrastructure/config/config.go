package config

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"time"
)

type Config struct {
	Service                 string
	AuthRequestsPerMinute   int
	Address                 string
	InternalAddress         string
	DatabaseURL             string
	JWTSecret               string
	S3Endpoint              string
	S3Region                string
	S3Bucket                string
	S3AccessKey             string
	S3SecretKey             string
	Origins                 []string
	CookieSecure            bool
	PoolMax                 int32
	TrustedProxyCIDRs       []netip.Prefix
	AuthURL                 string
	TrackerURL              string
	NotificationsURL        string
	TrackerAuthKey          string
	NotificationsAuthKey    string
	NotificationsTrackerKey string
	TrackerNotificationsKey string
	ClientTimeout           time.Duration
	Heartbeat               time.Duration
	OutboxPoll              time.Duration
	OutboxRetryMax          time.Duration
}

func Load(path string) (Config, error) {
	f, err := Read(path)
	if err != nil {
		return Config{}, err
	}

	secretsPath := f.SecretsFile
	if secretsPath == "" {
		secretsPath = ".env"
	} else if !filepath.IsAbs(secretsPath) {
		secretsPath = filepath.Join(filepath.Dir(path), secretsPath)
	}
	c := Config{
		Service:               f.Service,
		AuthRequestsPerMinute: f.HTTP.AuthRequestsPerMinute,
		Address:               f.HTTP.Address,
		InternalAddress:       f.HTTP.InternalAddress,
		S3Endpoint:            f.S3.Endpoint,
		S3Region:              f.S3.Region,
		S3Bucket:              f.S3.Bucket,
		Origins:               f.HTTP.Origins,
		CookieSecure:          f.HTTP.CookieSecure,
		PoolMax:               f.Database.MaxConnections,
		AuthURL:               f.Services.Auth,
		TrackerURL:            f.Services.Tracker,
		NotificationsURL:      f.Services.Notifications,
	}

	if err := c.loadSecrets(f, secretsPath); err != nil {
		return Config{}, err
	}

	for _, raw := range f.HTTP.TrustedProxyCIDRs {
		prefix, _ := netip.ParsePrefix(raw)
		c.TrustedProxyCIDRs = append(c.TrustedProxyCIDRs, prefix)
	}

	durations := []struct {
		raw    string
		target *time.Duration
	}{
		{f.Services.Timeout, &c.ClientTimeout},
		{f.HTTP.Heartbeat, &c.Heartbeat},
		{f.Outbox.PollInterval, &c.OutboxPoll},
		{f.Outbox.RetryMax, &c.OutboxRetryMax},
	}
	for _, v := range durations {
		if v.raw != "" {
			d, e := time.ParseDuration(v.raw)
			if e != nil || d <= 0 {
				return Config{}, fmt.Errorf("invalid configuration duration")
			}
			*v.target = d
		}
	}

	return c, nil
}
