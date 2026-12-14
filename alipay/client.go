package alipay

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/andywang2011/go-httplib"
)

// httpDo is swappable in tests (e.g. simulate transport failures).
var httpDo = func(c *http.Client, req *http.Request) (*http.Response, error) {
	return c.Do(req)
}

// Client is the Alipay open platform client. Create it with NewClient.
type Client struct {
	cfg        Config
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	gateway    string
	signType   string
	aesKey     string
	httpClient *http.Client
	retry      *retryManager
}

// gatewayZone is the fixed UTC+8 zone the Alipay gateway expects for timestamp,
// independent of the host time zone.
var gatewayZone = time.FixedZone("CST", 8*3600)

// NewClient builds an Alipay API client from config.
func NewClient(cfg Config) (API, error) {
	if cfg.Gateway == "" {
		cfg.Gateway = GatewayURL
	}
	if cfg.SignType == "" {
		cfg.SignType = SignTypeRSA2
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	if err := (&cfg).Validate(); err != nil {
		return nil, err
	}

	priv, err := ParsePKCS1PrivateKey(FormatPrivateKey(cfg.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("alipay private key: %w", err)
	}
	pub, err := ParsePKCS1PublicKey(FormatPublicKey(cfg.PublicKey))
	if err != nil {
		return nil, fmt.Errorf("alipay public key: %w", err)
	}

	if priv.N.BitLen() < minRSABits || pub.N.BitLen() < minRSABits {
		return nil, fmt.Errorf("alipay config: RSA keys must be at least %d bits", minRSABits)
	}

	retryCfg := cfg.RetryConfig
	normalizeRetry(&retryCfg)

	return &Client{
		cfg:        cfg,
		privateKey: priv,
		publicKey:  pub,
		gateway:    cfg.Gateway,
		signType:   cfg.SignType,
		aesKey:     cfg.AesKey,
		httpClient: newGatewayClient(cfg.Timeout),
		retry:      newRetryManager(retryCfg),
	}, nil
}

// newGatewayClient returns the HTTP client for the gateway. It never follows a
// redirect: a 307/308 would resend the signed form (app id, business data) to
// whatever host the response names.
func newGatewayClient(timeout time.Duration) *http.Client {
	c := httplib.NewClient(httplib.WithTimeout(timeout))
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c
}

// NewAlipayAPI is the Wire-friendly constructor; invalid config or keys are an error.
func NewAlipayAPI(cfg Config) (API, error) {
	return NewClient(cfg)
}

// AppID returns the configured Alipay app ID.
func (c *Client) AppID() string {
	return c.cfg.AppID
}

// DecryptMobile verifies sign, the RSA2 signature Alipay returns next to the
// encrypted response, against the configured Alipay public key and then
// decrypts ciphertext. It does not depend on Config.VerifySign.
func (c *Client) DecryptMobile(_ context.Context, ciphertext, sign string) (string, error) {
	if c.aesKey == "" {
		return "", fmt.Errorf("alipay config: aes_key is required for DecryptMobile")
	}
	return decryptSignedMobile(c.aesKey, ciphertext, sign, c.signType, c.publicKey)
}

// BaseResp holds the fields common to all Alipay business responses.
type BaseResp struct {
	Code    string `json:"code,omitempty"`
	Msg     string `json:"msg,omitempty"`
	SubCode string `json:"sub_code,omitempty"`
	SubMsg  string `json:"sub_msg,omitempty"`
}

type errorResponseBody struct {
	ErrorResponse struct {
		Code    string `json:"code"`
		Msg     string `json:"msg"`
		SubCode string `json:"sub_code"`
		SubMsg  string `json:"sub_msg"`
	} `json:"error_response"`
}

// maxResponseBytes bounds a gateway response; larger ones are rejected.
// minRSABits is the floor Alipay itself requires for RSA2 keys.
const minRSABits = 2048

const maxResponseBytes = 4 << 20

// retrySafeAPI reports whether sending the API twice cannot apply a change twice.
func retrySafeAPI(name string) bool {
	return strings.HasSuffix(name, "query") || strings.HasSuffix(name, ".get")
}

func (c *Client) doCall(ctx context.Context, req IAlipay, resp any) error {
	if !retrySafeAPI(req.ApiName()) {
		return c.doCallOnce(ctx, req, resp)
	}
	return c.retry.execute(ctx, func(ctx context.Context) error {
		return c.doCallOnce(ctx, req, resp)
	})
}

func (c *Client) doCallOnce(ctx context.Context, req IAlipay, resp any) error {
	params, err := c.makeRequestParams(req)
	if err != nil {
		return err
	}

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.gateway, strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", ContentType)

	httpResp, err := httpDo(c.httpClient, httpReq)
	if err != nil {
		return err
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxResponseBytes {
		return fmt.Errorf("alipay http status %d: response over %d bytes", httpResp.StatusCode, maxResponseBytes)
	}
	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		// The body is left out: it can carry business data (an order, a user).
		return fmt.Errorf("alipay http status %d", httpResp.StatusCode)
	}

	return c.decodeResponse(body, responseNodeName(req.ApiName()), resp)
}

// responseNodeName is the top-level key of a synchronous response, e.g.
// alipay.system.oauth.token -> alipay_system_oauth_token_response.
func responseNodeName(apiName string) string {
	return strings.ReplaceAll(apiName, ".", "_") + "_response"
}

// decodeResponse verifies, then parses, a synchronous gateway response.
//
// The signed content is the raw bytes of the response node (the value of
// "<method>_response" or of a top-level "error_response"), exactly as the
// gateway sent them; nothing is re-encoded (S-002). Verification runs before
// anything is parsed. It is on unless Config.AllowUnsignedResponse is set; a
// present sign is always checked.
func (c *Client) decodeResponse(body []byte, nodeName string, resp any) error {
	env, err := parseResponseEnvelope(body, nodeName)
	if err != nil {
		return err
	}
	verified := false
	switch {
	case env.sign != "":
		if err := verifySign(env.node, c.signType, env.sign, c.publicKey); err != nil {
			return fmt.Errorf("%w: %w", ErrSignMismatch, err)
		}
		verified = true
	case c.cfg.AllowUnsignedResponse:
	case env.isError:
		// Gateway-level errors (bad app_id, bad request signature...) may come
		// without sign. They are still failures, reported as unverified.
	default:
		return ErrMissingSign
	}
	if env.isError {
		return parseErrorNode(env.node, string(body), verified)
	}
	if err := json.Unmarshal(body, resp); err != nil {
		return fmt.Errorf("alipay unmarshal: %w", err)
	}
	return nil
}

type responseEnvelope struct {
	node    []byte // raw bytes of the response node
	sign    string
	isError bool
}

// parseResponseEnvelope walks the top-level object once, keeping the raw bytes
// of each value. Only top-level keys count (a value containing the text
// "error_response" is just data). Keys that collide case-insensitively are
// rejected, because encoding/json would match either one to the same field.
func parseResponseEnvelope(body []byte, nodeName string) (*responseEnvelope, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("%w: not a JSON object", ErrMalformedResponse)
	}
	seen := map[string]bool{}
	var success, errNode []byte
	env := &responseEnvelope{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
		}
		key, _ := tok.(string)
		folded := strings.ToLower(key)
		if seen[folded] {
			return nil, fmt.Errorf("%w: duplicate key %q", ErrMalformedResponse, key)
		}
		seen[folded] = true
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
		}
		switch key {
		case nodeName:
			success = raw
		case ErrorResponse:
			errNode = raw
		case "sign":
			if err := json.Unmarshal(raw, &env.sign); err != nil {
				return nil, fmt.Errorf("%w: sign is not a string", ErrMalformedResponse)
			}
		}
	}
	if _, err := dec.Token(); err != nil { // closing '}'
		return nil, fmt.Errorf("%w: %w", ErrMalformedResponse, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data after response object", ErrMalformedResponse)
	}
	switch {
	case success != nil && errNode != nil:
		return nil, fmt.Errorf("%w: both %s and error_response present", ErrMalformedResponse, nodeName)
	case success != nil:
		env.node = success
	case errNode != nil:
		env.node, env.isError = errNode, true
	default:
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, nodeName)
	}
	return env, nil
}

func parseErrorNode(node []byte, raw string, verified bool) error {
	var er struct {
		Code    string `json:"code"`
		Msg     string `json:"msg"`
		SubCode string `json:"sub_code"`
		SubMsg  string `json:"sub_msg"`
	}
	if err := json.Unmarshal(node, &er); err != nil {
		return &Error{RawBody: raw, Msg: raw, Verified: verified}
	}
	return &Error{
		Code: er.Code, Msg: er.Msg, SubCode: er.SubCode, SubMsg: er.SubMsg,
		RawBody: raw, Verified: verified,
	}
}

func parseErrorResponse(raw string) error {
	var er errorResponseBody
	if err := json.Unmarshal([]byte(raw), &er); err != nil {
		return &Error{RawBody: raw, Msg: raw}
	}
	return &Error{
		Code:    er.ErrorResponse.Code,
		Msg:     er.ErrorResponse.Msg,
		SubCode: er.ErrorResponse.SubCode,
		SubMsg:  er.ErrorResponse.SubMsg,
		RawBody: raw,
	}
}

func (c *Client) makeRequestParams(req IAlipay) (map[string]string, error) {
	data := map[string]string{
		"app_id":    c.cfg.AppID,
		"method":    req.ApiName(),
		"format":    Format,
		"charset":   Charset,
		"sign_type": c.signType,
		"timestamp": time.Now().In(gatewayZone).Format("2006-01-02 15:04:05"),
		"version":   Version,
	}
	for k, v := range req.ApiParam() {
		data[k] = v
	}
	if c.signType != SignTypeRSA2 {
		return nil, ErrUnsupportedSignType
	}
	sign, err := signWithPrivateKey(data, c.privateKey, crypto.SHA256)
	if err != nil {
		return nil, err
	}
	data["sign"] = sign
	return data, nil
}

// Request is deprecated; use doCall via API methods.
func (c *Client) Request(ctx context.Context, alipay IAlipay, result interface{}) error {
	return c.doCall(ctx, alipay, result)
}

// MakeRequestParams is deprecated; use makeRequestParams.
func (c *Client) MakeRequestParams(alipay IAlipay) (map[string]string, error) {
	return c.makeRequestParams(alipay)
}
