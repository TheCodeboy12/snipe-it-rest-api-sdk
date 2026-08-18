package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type HardwareAuditRequest struct {
	AssetTag      *param.Nullable[string]  `json:"asset_tag,omitempty" xml:"asset_tag,omitempty"`
	LocationID    *param.Nullable[float64] `json:"location_id,omitempty" xml:"location_id,omitempty"`
	NextAuditDate *param.Nullable[string]  `json:"next_audit_date,omitempty" xml:"next_audit_date,omitempty"`
}

func (h HardwareAuditRequest) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HardwareAuditRequest to string"
	}
	return string(jsonData)
}

func (h *HardwareAuditRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, h)
}
