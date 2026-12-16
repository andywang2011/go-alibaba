package alipay

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingSign is returned when response signature verification is enabled
	// but the gateway response carries no sign field.
	ErrMissingSign = errors.New("alipay response sign is missing")
	// ErrUnsupportedSignType is returned for any sign type other than RSA2 (SHA256withRSA).
	// The legacy RSA (SHA1withRSA) sign type is rejected as cryptographically weak.
	ErrUnsupportedSignType = errors.New("alipay unsupported sign_type: only RSA2 is allowed")
	// ErrSignMismatch is returned when the response sign does not verify against
	// the raw response node and the Alipay public key.
	ErrSignMismatch = errors.New("alipay response sign verification failed")
	// ErrMalformedResponse is returned for a gateway body that is not a single
	// JSON object with exactly one response node (duplicate or case-colliding
	// top-level keys, both a success node and error_response, trailing data).
	ErrMalformedResponse = errors.New("alipay malformed response")
	// ErrMissingBizCode is returned when a business response carries no code.
	ErrMissingBizCode = errors.New("alipay response has no business code")
)

// Error represents a structured Alipay gateway or business error.
type Error struct {
	Code    string
	Msg     string
	SubCode string
	SubMsg  string
	RawBody string
	// Verified is true when the error came from a gateway error_response whose
	// signature was verified; false for unsigned gateway errors.
	Verified bool
}

// Error returns the gateway code and message, extended with the sub code and
// sub message when the gateway supplied them.
func (e *Error) Error() string {
	if e.SubCode != "" || e.SubMsg != "" {
		return fmt.Sprintf("alipay error code=%s msg=%s sub_code=%s sub_msg=%s", e.Code, e.Msg, e.SubCode, e.SubMsg)
	}
	return fmt.Sprintf("alipay error code=%s msg=%s", e.Code, e.Msg)
}

// IsAlipayError reports whether err is an *Error.
func IsAlipayError(err error) (*Error, bool) {
	var ae *Error
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

// IsSuccess reports whether the Alipay business code indicates success.
func (b BaseResp) IsSuccess() bool {
	return b.Code == SuccessCode
}

// NewAlipayErrorFromBase builds an Error from BaseResp fields.
func NewAlipayErrorFromBase(code, msg, subCode, subMsg string) *Error {
	return &Error{
		Code:    code,
		Msg:     msg,
		SubCode: subCode,
		SubMsg:  subMsg,
	}
}

// bizErrFromBase returns an error unless the business code is SuccessCode.
// An empty code is a failure (ErrMissingBizCode).
func bizErrFromBase(b BaseResp) error {
	if b.IsSuccess() {
		return nil
	}
	if b.Code == "" {
		return ErrMissingBizCode
	}
	return NewAlipayErrorFromBase(b.Code, b.Msg, b.SubCode, b.SubMsg)
}
