package config

import "fmt"

type secretBinding struct {
	name   string
	target *string
}

func (c *Config) loadSecrets(f File, path string) error {
	password, err := requiredSecret("TRACKER_DATABASE_PASSWORD", path)
	if err != nil {
		return err
	}
	c.DatabaseURL = f.Database.URL(password)
	secrets := []secretBinding{
		{"S3_ACCESS_KEY", &c.S3AccessKey},
		{"S3_SECRET_KEY", &c.S3SecretKey},
		{"TRACKER_AUTH_KEY", &c.TrackerAuthKey},
		{"NOTIFICATIONS_TRACKER_KEY", &c.NotificationsTrackerKey},
		{"TRACKER_NOTIFICATIONS_KEY", &c.TrackerNotificationsKey},
	}

	for _, secret := range secrets {
		v, e := requiredSecret(secret.name, path)
		if e != nil {
			return e
		}
		if len(v) < 32 && secret.name != "S3_ACCESS_KEY" && secret.name != "S3_SECRET_KEY" {
			return fmt.Errorf("%s must contain at least 32 bytes", secret.name)
		}
		*secret.target = v
	}
	return nil
}
