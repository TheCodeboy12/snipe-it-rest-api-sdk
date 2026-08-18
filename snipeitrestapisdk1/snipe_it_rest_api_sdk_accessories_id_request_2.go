package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKAccessoriesIDRequest2 struct {
	Name           *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Qty            *param.Nullable[float64] `json:"qty,omitempty" xml:"qty,omitempty"`
	OrderNumber    *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	PurchaseCost   *param.Nullable[float64] `json:"purchase_cost,omitempty" xml:"purchase_cost,omitempty"`
	PurchaseDate   *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	ModelNumber    *param.Nullable[string]  `json:"model_number,omitempty" xml:"model_number,omitempty"`
	CategoryID     *param.Nullable[float64] `json:"category_id,omitempty" xml:"category_id,omitempty"`
	CompanyID      *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
	LocationID     *param.Nullable[float64] `json:"location_id,omitempty" xml:"location_id,omitempty"`
	ManufacturerID *param.Nullable[float64] `json:"manufacturer_id,omitempty" xml:"manufacturer_id,omitempty"`
	SupplierID     *param.Nullable[float64] `json:"supplier_id,omitempty" xml:"supplier_id,omitempty"`
}

func (s SnipeItRestAPISDKAccessoriesIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKAccessoriesIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKAccessoriesIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
