package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type AccessoriesIDCheckoutRequest struct {
	AssignedUser *param.Nullable[float64] `json:"assigned_user,omitempty" xml:"assigned_user,omitempty"`
	Note         *param.Nullable[string]  `json:"note,omitempty" xml:"note,omitempty"`
	CheckoutQty  *param.Nullable[float64] `json:"checkout_qty,omitempty" xml:"checkout_qty,omitempty"`
}

func (a AccessoriesIDCheckoutRequest) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AccessoriesIDCheckoutRequest to string"
	}
	return string(jsonData)
}

func (a *AccessoriesIDCheckoutRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, a)
}
