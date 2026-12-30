package assetgw

import (
	"errors"
	"fmt"
)

// Volcengine OpenAPI response envelope. Field names match
// volcengine-go-sdk's response.VolcengineResponse so the universal client
// unwraps Result on success and surfaces ResponseMetadata.Error on failure.

type volcError struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

type volcRespMeta struct {
	RequestID string `json:"RequestId"`
	// UpstreamRequestID is the China Mobile AICC requestId of the upstream call
	// that produced this response. Customers can quote it to 移动云 support
	// without having to ask us to correlate logs first.
	UpstreamRequestID string     `json:"UpstreamRequestId,omitempty"`
	Action            string     `json:"Action"`
	Version           string     `json:"Version"`
	Service           string     `json:"Service,omitempty"`
	Region            string     `json:"Region,omitempty"`
	Error             *volcError `json:"Error,omitempty"`
}

type volcEnvelope struct {
	ResponseMetadata volcRespMeta `json:"ResponseMetadata"`
	Result           any          `json:"Result,omitempty"`
}

// apiError is an internal error carrying the Volcengine error Code plus the
// HTTP status to return. The universal client treats any non-2xx body with
// ResponseMetadata.Error.Code set as a service error.
//
// Message is public and serialized to the caller. detail is internal: it holds
// raw upstream/DB error text for server-side logging and is NEVER serialized,
// so internal schema/infra details cannot leak to clients.
type apiError struct {
	HTTPStatus int
	Code       string
	Message    string
	detail     string
}

func (e *apiError) Error() string {
	if e.detail != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.detail)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func errInvalidParam(msg string) *apiError {
	return &apiError{HTTPStatus: 400, Code: "InvalidParameter", Message: msg}
}

func errInvalidAction(action string) *apiError {
	return &apiError{HTTPStatus: 400, Code: "InvalidAction",
		Message: fmt.Sprintf("unsupported or unimplemented action: %s", action)}
}

func errUnauthorized(msg string) *apiError {
	return &apiError{HTTPStatus: 403, Code: "AuthenticationError", Message: msg}
}

func errNotFound(msg string) *apiError {
	return &apiError{HTTPStatus: 404, Code: "ResourceNotFound", Message: msg}
}

// errInternal returns a 500 with a generic public message; detail is kept
// internal for logging only.
func errInternal(detail string) *apiError {
	return &apiError{HTTPStatus: 500, Code: "InternalError", Message: "internal server error", detail: detail}
}

const maxUpstreamErrLen = 500

// toAPIError normalizes any error into an *apiError. Upstream AICC failures
// become a 502 with a generic message (the raw upstream body is kept in detail
// for logging, never returned to the caller); already-typed apiErrors pass
// through; anything else is a 500.
func toAPIError(err error) *apiError {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae
	}
	var ue *aiccError
	if errors.As(err, &ue) {
		detail := ue.Body
		if len(detail) > maxUpstreamErrLen {
			detail = detail[:maxUpstreamErrLen]
		}
		return &apiError{HTTPStatus: 502, Code: "AICCUpstreamError", Message: "upstream service error", detail: detail}
	}
	return &apiError{HTTPStatus: 500, Code: "InternalError", Message: "internal server error", detail: err.Error()}
}

// newResultEnvelope wraps a successful Result.
func newResultEnvelope(requestID, upstreamRequestID, action, version string, result any) volcEnvelope {
	return volcEnvelope{
		ResponseMetadata: volcRespMeta{
			RequestID: requestID, UpstreamRequestID: upstreamRequestID,
			Action: action, Version: version, Service: "ark", Region: "cn-beijing",
		},
		Result: result,
	}
}

// newErrorEnvelope wraps an error.
func newErrorEnvelope(requestID, upstreamRequestID, action, version string, ae *apiError) volcEnvelope {
	return volcEnvelope{
		ResponseMetadata: volcRespMeta{
			RequestID: requestID, UpstreamRequestID: upstreamRequestID,
			Action: action, Version: version, Service: "ark", Region: "cn-beijing",
			Error: &volcError{Code: ae.Code, Message: ae.Message},
		},
	}
}
