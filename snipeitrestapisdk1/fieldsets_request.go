package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type FieldsetsRequest struct {
	Name *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
}

func (f FieldsetsRequest) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FieldsetsRequest to string"
	}
	return string(jsonData)
}

func (f *FieldsetsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, f)
}
