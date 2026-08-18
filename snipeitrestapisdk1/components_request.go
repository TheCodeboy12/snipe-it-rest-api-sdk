package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ComponentsRequest struct {
	Name         *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Qty          *param.Nullable[float64] `json:"qty,omitempty" xml:"qty,omitempty"`
	CategoryID   *param.Nullable[float64] `json:"category_id,omitempty" xml:"category_id,omitempty"`
	LocationID   *param.Nullable[float64] `json:"location_id,omitempty" xml:"location_id,omitempty"`
	CompanyID    *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
	OrderNumber  *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	PurchaseDate *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	PurchaseCost *param.Nullable[float64] `json:"purchase_cost,omitempty" xml:"purchase_cost,omitempty"`
	MinAmt       *param.Nullable[float64] `json:"min_amt,omitempty" xml:"min_amt,omitempty"`
	Serial       *param.Nullable[string]  `json:"serial,omitempty" xml:"serial,omitempty"`
	ModelNumber  *param.Nullable[string]  `json:"model_number,omitempty" xml:"model_number,omitempty"`
}

func (c ComponentsRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ComponentsRequest to string"
	}
	return string(jsonData)
}

func (c *ComponentsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}
