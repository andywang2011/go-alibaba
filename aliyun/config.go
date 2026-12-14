package aliyun

import (
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultGreenHost is the default Green content-moderation endpoint (Shanghai).
	DefaultGreenHost = "https://green.cn-shanghai.aliyuncs.com"
	// GreenSuccessCode is the response code the Green API returns on success.
	GreenSuccessCode = 200
)

// Config holds Alibaba Cloud Green (content moderation) client settings.
// Fill this struct in the application layer (not from viper inside this library).
type Config struct {
	// Host is the Green API endpoint (region-specific).
	Host string
	// AccessKeyID is the Alibaba Cloud access key ID.
	AccessKeyID string
	// AccessKeySecret is the Alibaba Cloud access key secret.
	AccessKeySecret string
	// Timeout is the HTTP client timeout.
	Timeout time.Duration
}

// DefaultConfig returns defaults for tests and local development.
func DefaultConfig() Config {
	return Config{
		Host:    DefaultGreenHost,
		Timeout: 10 * time.Second,
	}
}

// ConfigDefault is an alias for DefaultConfig (naming consistency across go-* libs).
func ConfigDefault() Config { return DefaultConfig() }

// Validate checks required fields.
func (c Config) Validate() error {
	if c.Host == "" {
		return fmt.Errorf("aliyun green config: host is required")
	}
	if c.AccessKeyID == "" {
		return fmt.Errorf("aliyun green config: access_key_id is required")
	}
	if c.AccessKeySecret == "" {
		return fmt.Errorf("aliyun green config: access_key_secret is required")
	}
	u, err := url.Parse(c.Host)
	if err != nil || u.Host == "" {
		return fmt.Errorf("aliyun green config: host %q is not a valid URL", c.Host)
	}
	if u.Scheme != "https" {
		// Requests carry the access key id and a signature over the body; only
		// a loopback mock may use plain http.
		h := u.Hostname()
		ip, perr := netip.ParseAddr(h)
		loopback := strings.EqualFold(h, "localhost") || (perr == nil && ip.IsLoopback())
		if u.Scheme != "http" || !loopback {
			return fmt.Errorf("aliyun green config: host must be https (http is allowed for loopback only)")
		}
	}
	return nil
}

// String masks the access key secret; GoString and LogValue keep %#v and slog
// handlers (JSON included) on the same masked form.
func (c Config) String() string {
	secret := ""
	if c.AccessKeySecret != "" {
		secret = "***"
	}
	return fmt.Sprintf("aliyun.Config{Host:%q AccessKeyID:%q AccessKeySecret:%q Timeout:%s}", c.Host, c.AccessKeyID, secret, c.Timeout)
}

// GoString implements fmt.GoStringer.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
