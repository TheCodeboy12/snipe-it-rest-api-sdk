package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ComponentsIDCheckoutRequest struct {
	AssignedTo  *param.Nullable[float64] `json:"assigned_to,omitempty" xml:"assigned_to,omitempty"`
	AssignedQty *param.Nullable[float64] `json:"assigned_qty,omitempty" xml:"assigned_qty,omitempty"`
}

func (c ComponentsIDCheckoutRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ComponentsIDCheckoutRequest to string"
	}
	return string(jsonData)
}

func (c *ComponentsIDCheckoutRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}
