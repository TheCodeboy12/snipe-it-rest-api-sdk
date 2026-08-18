package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKHardwareIDRequest1 struct {
	AssetTag         *param.Nullable[string]  `json:"asset_tag,omitempty" xml:"asset_tag,omitempty"`
	StatusID         *param.Nullable[float64] `json:"status_id,omitempty" xml:"status_id,omitempty"`
	ModelID          *param.Nullable[float64] `json:"model_id,omitempty" xml:"model_id,omitempty"`
	Notes            *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	LastCheckout     *param.Nullable[string]  `json:"last_checkout,omitempty" xml:"last_checkout,omitempty"`
	AssignedUser     *param.Nullable[any]     `json:"assigned_user,omitempty" xml:"assigned_user,omitempty"`
	AssignedLocation *param.Nullable[any]     `json:"assigned_location,omitempty" xml:"assigned_location,omitempty"`
	AssignedAsset    *param.Nullable[any]     `json:"assigned_asset,omitempty" xml:"assigned_asset,omitempty"`
	CompanyID        *param.Nullable[any]     `json:"company_id,omitempty" xml:"company_id,omitempty"`
	Serial           *param.Nullable[string]  `json:"serial,omitempty" xml:"serial,omitempty"`
	OrderNumber      *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	WarrantyMonths   *param.Nullable[any]     `json:"warranty_months,omitempty" xml:"warranty_months,omitempty"`
	PurchaseCost     *param.Nullable[any]     `json:"purchase_cost,omitempty" xml:"purchase_cost,omitempty"`
	PurchaseDate     *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	Requestable      *param.Nullable[bool]    `json:"requestable,omitempty" xml:"requestable,omitempty"`
	Archived         *param.Nullable[bool]    `json:"archived,omitempty" xml:"archived,omitempty"`
	RtdLocationID    *param.Nullable[any]     `json:"rtd_location_id,omitempty" xml:"rtd_location_id,omitempty"`
	Name             *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	LocationID       *param.Nullable[any]     `json:"location_id,omitempty" xml:"location_id,omitempty"`
	Image            *param.Nullable[string]  `json:"image,omitempty" xml:"image,omitempty"`
	Byod             *param.Nullable[float64] `json:"byod,omitempty" xml:"byod,omitempty"`
}

func (s SnipeItRestAPISDKHardwareIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKHardwareIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKHardwareIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
