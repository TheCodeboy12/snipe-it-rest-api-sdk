package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ConsumablesIDCheckoutRequest struct {
	AssignedTo  *param.Nullable[float64] `json:"assigned_to,omitempty" xml:"assigned_to,omitempty"`
	CheckoutQty *param.Nullable[float64] `json:"checkout_qty,omitempty" xml:"checkout_qty,omitempty"`
}

func (c ConsumablesIDCheckoutRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ConsumablesIDCheckoutRequest to string"
	}
	return string(jsonData)
}

func (c *ConsumablesIDCheckoutRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}
