package aliyun

import (
	"errors"
	"fmt"
)

// ErrInvalidInput is returned for empty or oversized text and for an image URL
// that is not an absolute http(s) URL; nothing is sent to Green then.
var ErrInvalidInput = errors.New("aliyun green: invalid input")

const (
	// MaxTextBytes bounds the text of one CheckText call (Green accepts at most
	// 10000 characters; this keeps a request body small and predictable).
	MaxTextBytes = 64 << 10
	// MaxURLBytes bounds an image URL.
	MaxURLBytes = 2048
)

// GreenError represents an HTTP or gateway error from Green.
type GreenError struct {
	HTTPStatus int
	Code       int
	Msg        string
	RawBody    string
}

// Error returns the Green code and message, prefixed with the HTTP status when
// the failure happened at the HTTP layer.
func (e *GreenError) Error() string {
	if e.HTTPStatus > 0 {
		return fmt.Sprintf("aliyun green http=%d code=%d msg=%s", e.HTTPStatus, e.Code, e.Msg)
	}
	return fmt.Sprintf("aliyun green code=%d msg=%s", e.Code, e.Msg)
}

// IsGreenError reports whether err is a *GreenError.
func IsGreenError(err error) (*GreenError, bool) {
	var ge *GreenError
	if errors.As(err, &ge) {
		return ge, true
	}
	return nil, false
}

// IsSuccess reports whether the Green business response succeeded (code == 200).
func (r *GreenResp) IsSuccess() bool {
	return r != nil && r.Code == GreenSuccessCode
}
