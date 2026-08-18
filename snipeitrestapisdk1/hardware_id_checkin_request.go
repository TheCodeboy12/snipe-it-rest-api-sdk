package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type HardwareIDCheckinRequest struct {
	StatusID   *param.Nullable[any]    `json:"status_id,omitempty" xml:"status_id,omitempty"`
	Name       *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Note       *param.Nullable[string] `json:"note,omitempty" xml:"note,omitempty"`
	LocationID *param.Nullable[string] `json:"location_id,omitempty" xml:"location_id,omitempty"`
}

func (h HardwareIDCheckinRequest) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HardwareIDCheckinRequest to string"
	}
	return string(jsonData)
}

func (h *HardwareIDCheckinRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, h)
}
