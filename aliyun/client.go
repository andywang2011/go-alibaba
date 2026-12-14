package aliyun

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/andywang2011/go-httplib"
)

// jsonMarshalRequest may be replaced in tests to cover marshal error paths.
var jsonMarshalRequest = json.Marshal

// Client implements API.
type Client struct {
	cfg        Config
	httpClient *http.Client
}

// NewClient builds a Green client from cfg.
func NewClient(cfg Config) (API, error) {
	if cfg.Host == "" {
		cfg.Host = DefaultGreenHost
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	// A trailing slash would double up with the signed path ("//green/...").
	cfg.Host = strings.TrimRight(cfg.Host, "/")
	return &Client{
		cfg:        cfg,
		httpClient: httplib.NewClient(httplib.WithTimeout(cfg.Timeout)),
	}, nil
}

// NewGreenAPI is Wire-friendly: it returns the validation error instead of a nil API
// when cfg is invalid.
func NewGreenAPI(cfg Config) (API, error) {
	return NewClient(cfg)
}

// maxResponseBytes bounds a scan response; larger ones are rejected.
const maxResponseBytes = 4 << 20

// newDataID returns a random task id.
func newDataID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // never fails since Go 1.24
	return hex.EncodeToString(b[:])
}

// CheckText scans text with the antispam scene and returns the Green response.
func (c *Client) CheckText(ctx context.Context, content string) (*GreenResp, error) {
	path := "/green/text/scan"
	task := TextTask{
		DataId:  newDataID(),
		Content: content,
	}
	data := ScanRequest{
		Scenes: []string{"antispam"},
		Tasks:  []TextTask{task},
	}
	return c.doScan(ctx, path, data)
}

// CheckImage scans the image at imageURL with the antispam scene and returns the Green response.
func (c *Client) CheckImage(ctx context.Context, imageURL string) (*GreenResp, error) {
	path := "/green/image/scan"
	task := ImageTask{
		DataId: newDataID(),
		Url:    imageURL,
	}
	data := ScanRequest{
		Scenes: []string{"antispam"},
		Tasks:  []ImageTask{task},
	}
	return c.doScan(ctx, path, data)
}

func (c *Client) doScan(ctx context.Context, path string, requestData ScanRequest) (*GreenResp, error) {
	body, err := c.doRequest(ctx, path, requestData)
	if err != nil {
		return nil, err
	}
	var greenResp GreenResp
	if err = json.Unmarshal(body, &greenResp); err != nil {
		return nil, fmt.Errorf("aliyun green unmarshal: %w", err)
	}
	if !greenResp.IsSuccess() {
		// RawBody is left empty on purpose: a scan body can echo the content under review.
		return nil, &GreenError{Code: greenResp.Code, Msg: greenResp.Msg}
	}
	return &greenResp, nil
}

func (c *Client) doRequest(ctx context.Context, path string, requestData ScanRequest) ([]byte, error) {
	reqDataByte, err := jsonMarshalRequest(requestData)
	if err != nil {
		return nil, fmt.Errorf("aliyun green marshal: %w", err)
	}
	bodyStr := string(reqDataByte)

	req, err := http.NewRequestWithContext(ctx, greenMethod, c.cfg.Host+path, strings.NewReader(bodyStr))
	if err != nil {
		return nil, err
	}
	for k, v := range buildRequestHeader(bodyStr, path, c.cfg.AccessKeyID, c.cfg.AccessKeySecret) {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseBytes {
		return nil, &GreenError{HTTPStatus: resp.StatusCode, Msg: "response too large"}
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &GreenError{
			HTTPStatus: resp.StatusCode,
			RawBody:    string(body[:min(len(body), 512)]),
			Msg:        string(body[:min(len(body), 512)]),
		}
	}
	return body, nil
}
