package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type DepartmentsRequest struct {
	Name *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
}

func (d DepartmentsRequest) String() string {
	jsonData, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return "error converting struct: DepartmentsRequest to string"
	}
	return string(jsonData)
}

func (d *DepartmentsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, d)
}
