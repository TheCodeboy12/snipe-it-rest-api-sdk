package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKMaintenancesIDRequest1 struct {
	Name              *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	AssetID           *param.Nullable[float64] `json:"asset_id,omitempty" xml:"asset_id,omitempty"`
	SupplierID        *param.Nullable[float64] `json:"supplier_id,omitempty" xml:"supplier_id,omitempty"`
	MaintenanceTypeID *param.Nullable[float64] `json:"maintenance_type_id,omitempty" xml:"maintenance_type_id,omitempty"`
	StartDate         *param.Nullable[string]  `json:"start_date,omitempty" xml:"start_date,omitempty"`
	IsWarranty        *param.Nullable[bool]    `json:"is_warranty,omitempty" xml:"is_warranty,omitempty"`
	Cost              *param.Nullable[float64] `json:"cost,omitempty" xml:"cost,omitempty"`
	Notes             *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	CompletionDate    *param.Nullable[string]  `json:"completion_date,omitempty" xml:"completion_date,omitempty"`
}

func (s SnipeItRestAPISDKMaintenancesIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKMaintenancesIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKMaintenancesIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
