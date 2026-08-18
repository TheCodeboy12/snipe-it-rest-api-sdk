package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type HardwareRequest struct {
	AssetTag       *param.Nullable[string]  `json:"asset_tag,omitempty" xml:"asset_tag,omitempty"`
	StatusID       *param.Nullable[float64] `json:"status_id,omitempty" xml:"status_id,omitempty"`
	ModelID        *param.Nullable[float64] `json:"model_id,omitempty" xml:"model_id,omitempty"`
	Name           *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Image          *param.Nullable[string]  `json:"image,omitempty" xml:"image,omitempty"`
	Serial         *param.Nullable[string]  `json:"serial,omitempty" xml:"serial,omitempty"`
	PurchaseDate   *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	PurchaseCost   *param.Nullable[float64] `json:"purchase_cost,omitempty" xml:"purchase_cost,omitempty"`
	OrderNumber    *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	Notes          *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	Archived       *param.Nullable[bool]    `json:"archived,omitempty" xml:"archived,omitempty"`
	WarrantyMonths *param.Nullable[any]     `json:"warranty_months,omitempty" xml:"warranty_months,omitempty"`
	Depreciate     *param.Nullable[bool]    `json:"depreciate,omitempty" xml:"depreciate,omitempty"`
	SupplierID     *param.Nullable[any]     `json:"supplier_id,omitempty" xml:"supplier_id,omitempty"`
	Requestable    *param.Nullable[bool]    `json:"requestable,omitempty" xml:"requestable,omitempty"`
	RtdLocationID  *param.Nullable[any]     `json:"rtd_location_id,omitempty" xml:"rtd_location_id,omitempty"`
	LastAuditDate  *param.Nullable[string]  `json:"last_audit_date,omitempty" xml:"last_audit_date,omitempty"`
	LocationID     *param.Nullable[any]     `json:"location_id,omitempty" xml:"location_id,omitempty"`
	Byod           *param.Nullable[bool]    `json:"byod,omitempty" xml:"byod,omitempty"`
}

func (h HardwareRequest) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HardwareRequest to string"
	}
	return string(jsonData)
}

func (h *HardwareRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, h)
}
