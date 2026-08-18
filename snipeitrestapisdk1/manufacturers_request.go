package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ManufacturersRequest struct {
	Name *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
}

func (m ManufacturersRequest) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: ManufacturersRequest to string"
	}
	return string(jsonData)
}

func (m *ManufacturersRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, m)
}
