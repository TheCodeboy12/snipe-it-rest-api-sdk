package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type FieldsIDAssociateRequest struct {
	FieldsetID *param.Nullable[float64] `json:"fieldset_id,omitempty" xml:"fieldset_id,omitempty"`
}

func (f FieldsIDAssociateRequest) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FieldsIDAssociateRequest to string"
	}
	return string(jsonData)
}

func (f *FieldsIDAssociateRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, f)
}
