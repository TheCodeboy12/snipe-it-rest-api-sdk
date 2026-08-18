package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type FieldsIDDisassociateRequest struct {
	FieldsetID *param.Nullable[float64] `json:"fieldset_id,omitempty" xml:"fieldset_id,omitempty"`
}

func (f FieldsIDDisassociateRequest) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FieldsIDDisassociateRequest to string"
	}
	return string(jsonData)
}

func (f *FieldsIDDisassociateRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, f)
}
