package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ComponentsIDCheckinRequest struct {
	CheckinQty *param.Nullable[float64] `json:"checkin_qty,omitempty" xml:"checkin_qty,omitempty"`
}

func (c ComponentsIDCheckinRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ComponentsIDCheckinRequest to string"
	}
	return string(jsonData)
}

func (c *ComponentsIDCheckinRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}
