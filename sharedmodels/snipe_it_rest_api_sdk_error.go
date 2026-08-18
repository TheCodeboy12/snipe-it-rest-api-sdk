package sharedmodels

import (
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest/httptransport"
	"net/http"
)

// SnipeItRestAPISDKError wraps API errors with detailed metadata including status code, headers, and raw response.
// It implements the error interface and provides structured access to error information.
type SnipeItRestAPISDKError[T any] struct {
	Err      error
	Data     *T
	Body     []byte
	Raw      *http.Response
	Metadata SnipeItRestAPISDKErrorMetadata
}

// SnipeItRestAPISDKErrorMetadata contains HTTP metadata associated with an error response.
type SnipeItRestAPISDKErrorMetadata struct {
	Headers    map[string]string
	StatusCode int
}

// NewSnipeItRestAPISDKError creates a new SnipeItRestAPISDKError from an internal transport error.
// It extracts error details, body, status code, and headers into a user-facing error structure.
func NewSnipeItRestAPISDKError[T any](transportError *httptransport.ErrorResponse[T]) *SnipeItRestAPISDKError[T] {
	return &SnipeItRestAPISDKError[T]{
		Err:  transportError.GetError(),
		Data: transportError.Data,
		Body: transportError.GetBody(),
		Raw:  transportError.Raw,
		Metadata: SnipeItRestAPISDKErrorMetadata{
			StatusCode: transportError.GetStatusCode(),
			Headers:    transportError.GetHeaders(),
		},
	}
}

// Error implements the error interface, returning the error message string.
func (e *SnipeItRestAPISDKError[T]) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

// Unwrap returns the underlying error, enabling errors.Is and errors.As to traverse the chain.
func (e *SnipeItRestAPISDKError[T]) Unwrap() error {
	return e.Err
}

// GetData returns the deserialized error response data.
// Returns nil if unmarshaling failed or the response body was empty.
func (e *SnipeItRestAPISDKError[T]) GetData() *T {
	return e.Data
}

// GetBody returns the raw response body bytes from the error response.
// Returns nil if no response body was received.
func (e *SnipeItRestAPISDKError[T]) GetBody() []byte {
	return e.Body
}
