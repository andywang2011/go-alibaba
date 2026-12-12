package alipay

import "fmt"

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
