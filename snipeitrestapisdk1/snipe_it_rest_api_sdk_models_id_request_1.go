package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKModelsIDRequest1 struct {
	Name           *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	CategoryID     *param.Nullable[float64] `json:"category_id,omitempty" xml:"category_id,omitempty"`
	ModelNumber    *param.Nullable[string]  `json:"model_number,omitempty" xml:"model_number,omitempty"`
	ManufacturerID *param.Nullable[float64] `json:"manufacturer_id,omitempty" xml:"manufacturer_id,omitempty"`
	FieldsetID     *param.Nullable[float64] `json:"fieldset_id,omitempty" xml:"fieldset_id,omitempty"`
	Eol            *param.Nullable[float64] `json:"eol,omitempty" xml:"eol,omitempty"`
	DepreciationID *param.Nullable[float64] `json:"depreciation_id,omitempty" xml:"depreciation_id,omitempty"`
	Notes          *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	Requestable    *param.Nullable[bool]    `json:"requestable,omitempty" xml:"requestable,omitempty"`
}

func (s SnipeItRestAPISDKModelsIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKModelsIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKModelsIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
