package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKConsumablesIDRequest2 struct {
	Name           *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Qty            *param.Nullable[float64] `json:"qty,omitempty" xml:"qty,omitempty"`
	CategoryID     *param.Nullable[float64] `json:"category_id,omitempty" xml:"category_id,omitempty"`
	CompanyID      *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
	OrderNumber    *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	ManufacturerID *param.Nullable[string]  `json:"manufacturer_id,omitempty" xml:"manufacturer_id,omitempty"`
	LocationID     *param.Nullable[string]  `json:"location_id,omitempty" xml:"location_id,omitempty"`
	Requestable    *param.Nullable[bool]    `json:"requestable,omitempty" xml:"requestable,omitempty"`
	PurchaseDate   *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	MinAmt         *param.Nullable[float64] `json:"min_amt,omitempty" xml:"min_amt,omitempty"`
	ModelNumber    *param.Nullable[string]  `json:"model_number,omitempty" xml:"model_number,omitempty"`
	ItemNo         *param.Nullable[string]  `json:"item_no,omitempty" xml:"item_no,omitempty"`
}

func (s SnipeItRestAPISDKConsumablesIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKConsumablesIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKConsumablesIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
