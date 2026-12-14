package alipay

import (
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// Gateway and protocol defaults.
const (
	GatewayURL    = "https://openapi.alipay.com/gateway.do"
	GateWayUrl    = GatewayURL // deprecated: use GatewayURL
	Format        = "JSON"
	Charset       = "utf-8"
	Version       = "1.0"
	ContentType   = "application/x-www-form-urlencoded;charset=utf-8"
	SignTypeRSA2  = "RSA2"
	ErrorResponse = "error_response"
	SuccessCode   = "10000"
)

// Config holds Alipay mini-program client configuration.
// Fill this struct in the application layer (not from viper inside this library).
type Config struct {
	// AppID is the Alipay application ID.
	AppID string
	// PrivateKey is the merchant RSA private key PEM.
	PrivateKey string
	// PublicKey is the Alipay platform RSA public key PEM.
	PublicKey string
	// Gateway is the OpenAPI gateway URL; defaults to GatewayURL.
	Gateway string
	// SignType must be RSA2 (default). The legacy RSA (SHA1) sign type is rejected.
	SignType string
	// AesKey is the optional AES key for encrypted responses.
	AesKey string
	// Timeout is the HTTP client timeout.
	Timeout time.Duration
	// VerifySign is kept for compatibility and ignored: response signature
	// verification is always on (S-002). Use AllowUnsignedResponse to turn it off.
	//
	// Deprecated: verification no longer depends on this field.
	VerifySign bool
	// AllowUnsignedResponse accepts gateway responses that carry no sign
	// (tests / sandboxes). Default false: an unsigned success response is
	// rejected with ErrMissingSign. A sign that is present is always verified.
	AllowUnsignedResponse bool
	// RetryConfig controls transient HTTP retry behavior.
	RetryConfig RetryConfig
}

// DefaultConfig returns defaults for tests and local development.
// VerifySign is enabled by default so production misconfiguration cannot
// silently accept unsigned / tampered gateway responses.
func DefaultConfig() Config {
	return Config{
		Gateway:    GatewayURL,
		SignType:   SignTypeRSA2,
		Timeout:    5 * time.Second,
		VerifySign: true,
	}
}

// ConfigDefault is an alias for DefaultConfig (naming consistency across go-* libs).
func ConfigDefault() Config { return DefaultConfig() }

// Validate checks required fields and applies retry defaults.
func (c *Config) Validate() error {
	if c.AppID == "" {
		return fmt.Errorf("alipay config: app_id is required")
	}
	if c.PrivateKey == "" {
		return fmt.Errorf("alipay config: private_key is required")
	}
	if c.PublicKey == "" {
		return fmt.Errorf("alipay config: public_key is required")
	}
	if c.SignType != "" && c.SignType != SignTypeRSA2 {
		return fmt.Errorf("alipay config: sign_type %q: %w", c.SignType, ErrUnsupportedSignType)
	}
	if c.AesKey != "" {
		kb, err := base64.StdEncoding.DecodeString(c.AesKey)
		if err != nil || (len(kb) != 16 && len(kb) != 24 && len(kb) != 32) {
			return fmt.Errorf("alipay config: aes_key must be base64 of a 16, 24 or 32 byte key")
		}
	}
	if err := c.validateGateway(); err != nil {
		return err
	}
	if c.RetryConfig.MaxAttempts <= 0 {
		c.RetryConfig = DefaultRetryConfig()
	} else {
		normalizeRetry(&c.RetryConfig)
	}
	return nil
}

// validateGateway insists on https: every request carries the app id and a
// signature over business data, and a downgraded or redirected gateway would
// let a network attacker read and replay them. Plain http is accepted only
// for a loopback host (local mocks and tests).
func (c *Config) validateGateway() error {
	if c.Gateway == "" {
		return nil
	}
	u, err := url.Parse(c.Gateway)
	if err != nil || u.Host == "" {
		return fmt.Errorf("alipay config: gateway %q is not a valid URL", c.Gateway)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		h := u.Hostname()
		if ip, err := netip.ParseAddr(h); strings.EqualFold(h, "localhost") || (err == nil && ip.IsLoopback()) {
			return nil
		}
	}
	return fmt.Errorf("alipay config: gateway must be https (http is allowed for loopback only)")
}

const redactedValue = "***"

func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return redactedValue
}

// String formats the config for logs with the private key and AES key masked.
func (c Config) String() string {
	return fmt.Sprintf("alipay.Config{AppID:%q Gateway:%q SignType:%q PrivateKey:%q PublicKey:%q AesKey:%q Timeout:%s AllowUnsignedResponse:%t}",
		c.AppID, c.Gateway, c.SignType, maskSecret(c.PrivateKey), c.PublicKey, maskSecret(c.AesKey), c.Timeout, c.AllowUnsignedResponse)
}

// GoString implements fmt.GoStringer so %#v does not leak secrets either.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer so structured loggers print the masked form.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
