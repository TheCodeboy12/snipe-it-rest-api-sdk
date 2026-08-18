package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type FieldsetsIDRequest struct {
	Name *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
}

func (f FieldsetsIDRequest) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FieldsetsIDRequest to string"
	}
	return string(jsonData)
}

func (f *FieldsetsIDRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, f)
}
