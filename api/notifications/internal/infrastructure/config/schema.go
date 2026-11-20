package config

type File struct {
	Service     string   `yaml:"service"`
	SecretsFile string   `yaml:"secrets_file"`
	HTTP        HTTP     `yaml:"http"`
	Database    Database `yaml:"database"`
	S3          S3       `yaml:"s3"`
	Services    Services `yaml:"services"`
	Outbox      Outbox   `yaml:"outbox"`
}
type HTTP struct {
	AuthRequestsPerMinute int      `yaml:"auth_requests_per_minute"`
	Address               string   `yaml:"address"`
	InternalAddress       string   `yaml:"internal_address"`
	Origins               []string `yaml:"origins"`
	CookieSecure          bool     `yaml:"cookie_secure"`
	TrustedProxyCIDRs     []string `yaml:"trusted_proxy_cidrs"`
	Heartbeat             string   `yaml:"heartbeat"`
}
type Database struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	User           string `yaml:"user"`
	Name           string `yaml:"name"`
	SSLMode        string `yaml:"ssl_mode"`
	MaxConnections int32  `yaml:"max_connections"`
}
type S3 struct {
	Endpoint string `yaml:"endpoint"`
	Region   string `yaml:"region"`
	Bucket   string `yaml:"bucket"`
}
type Services struct {
	Auth          string `yaml:"auth"`
	Tracker       string `yaml:"tracker"`
	Notifications string `yaml:"notifications"`
	Timeout       string `yaml:"timeout"`
}
type Outbox struct {
	PollInterval string `yaml:"poll_interval"`
	RetryMax     string `yaml:"retry_max"`
}
