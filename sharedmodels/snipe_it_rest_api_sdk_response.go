package sharedmodels

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest/httptransport"
	"net/http"
)

// SnipeItRestAPISDKResponse is the user-facing wrapper for API responses.
// It contains the deserialized data, raw HTTP response, and metadata like headers and status code.
type SnipeItRestAPISDKResponse[T any] struct {
	Data     T
	Raw      *http.Response
	Metadata SnipeItRestAPISDKResponseMetadata
}

// SnipeItRestAPISDKResponseMetadata contains HTTP metadata from the API response.
// Includes status code and headers for inspection and debugging.
type SnipeItRestAPISDKResponseMetadata struct {
	Headers    map[string]string
	StatusCode int
}

// NewSnipeItRestAPISDKResponse creates a new response wrapper from an internal transport response.
// Extracts data and metadata into a user-facing structure.
func NewSnipeItRestAPISDKResponse[T any](resp *httptransport.Response[T]) *SnipeItRestAPISDKResponse[T] {
	return &SnipeItRestAPISDKResponse[T]{
		Data: resp.Data,
		Raw:  resp.Raw,
		Metadata: SnipeItRestAPISDKResponseMetadata{
			StatusCode: resp.StatusCode,
			Headers:    resp.Headers,
		},
	}
}

// GetData returns the deserialized response data.
func (r *SnipeItRestAPISDKResponse[T]) GetData() T {
	return r.Data
}

// String returns a JSON representation of the response for debugging.
// Returns an error message if JSON marshaling fails.
func (r SnipeItRestAPISDKResponse[T]) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKResponse to string"
	}
	return string(jsonData)
}
