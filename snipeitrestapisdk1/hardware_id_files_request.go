package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type HardwareIDFilesRequest struct {
	File  *param.Nullable[string] `json:"file,omitempty" xml:"file,omitempty"`
	Notes *param.Nullable[string] `json:"notes,omitempty" xml:"notes,omitempty"`
}

func (h HardwareIDFilesRequest) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HardwareIDFilesRequest to string"
	}
	return string(jsonData)
}

func (h *HardwareIDFilesRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, h)
}
