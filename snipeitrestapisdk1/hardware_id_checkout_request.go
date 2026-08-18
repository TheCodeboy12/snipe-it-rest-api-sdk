package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type HardwareIDCheckoutRequest struct {
	StatusID         *param.Nullable[float64] `json:"status_id,omitempty" xml:"status_id,omitempty"`
	CheckoutToType   *param.Nullable[string]  `json:"checkout_to_type,omitempty" xml:"checkout_to_type,omitempty"`
	AssignedUser     *param.Nullable[float64] `json:"assigned_user,omitempty" xml:"assigned_user,omitempty"`
	AssignedAsset    *param.Nullable[float64] `json:"assigned_asset,omitempty" xml:"assigned_asset,omitempty"`
	AssignedLocation *param.Nullable[float64] `json:"assigned_location,omitempty" xml:"assigned_location,omitempty"`
	ExpectedCheckin  *param.Nullable[string]  `json:"expected_checkin,omitempty" xml:"expected_checkin,omitempty"`
	CheckoutAt       *param.Nullable[string]  `json:"checkout_at,omitempty" xml:"checkout_at,omitempty"`
	Name             *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Note             *param.Nullable[string]  `json:"note,omitempty" xml:"note,omitempty"`
}

func (h HardwareIDCheckoutRequest) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HardwareIDCheckoutRequest to string"
	}
	return string(jsonData)
}

func (h *HardwareIDCheckoutRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, h)
}
