package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2 struct {
	AssignedTo *param.Nullable[float64] `json:"assigned_to,omitempty" xml:"assigned_to,omitempty"`
	AssetID    *param.Nullable[float64] `json:"asset_id,omitempty" xml:"asset_id,omitempty"`
	Note       *param.Nullable[string]  `json:"note,omitempty" xml:"note,omitempty"`
}

func (s SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
