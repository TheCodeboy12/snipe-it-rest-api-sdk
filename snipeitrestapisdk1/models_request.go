package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ModelsRequest struct {
	Name           *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	CategoryID     *param.Nullable[float64] `json:"category_id,omitempty" xml:"category_id,omitempty"`
	ModelNumber    *param.Nullable[string]  `json:"model_number,omitempty" xml:"model_number,omitempty"`
	ManufacturerID *param.Nullable[float64] `json:"manufacturer_id,omitempty" xml:"manufacturer_id,omitempty"`
	Eol            *param.Nullable[float64] `json:"eol,omitempty" xml:"eol,omitempty"`
	FieldsetID     *param.Nullable[float64] `json:"fieldset_id,omitempty" xml:"fieldset_id,omitempty"`
}

func (m ModelsRequest) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: ModelsRequest to string"
	}
	return string(jsonData)
}

func (m *ModelsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, m)
}
