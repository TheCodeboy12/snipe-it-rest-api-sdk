package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKLicensesIDRequest2 struct {
	Name            *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	CategoryID      *param.Nullable[string]  `json:"category_id,omitempty" xml:"category_id,omitempty"`
	CompanyID       *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
	ExpirationDate  *param.Nullable[string]  `json:"expiration_date,omitempty" xml:"expiration_date,omitempty"`
	LicenseEmail    *param.Nullable[string]  `json:"license_email,omitempty" xml:"license_email,omitempty"`
	LicenseName     *param.Nullable[string]  `json:"license_name,omitempty" xml:"license_name,omitempty"`
	Serial          *param.Nullable[string]  `json:"serial,omitempty" xml:"serial,omitempty"`
	Maintained      *param.Nullable[bool]    `json:"maintained,omitempty" xml:"maintained,omitempty"`
	ManufacturerID  *param.Nullable[float64] `json:"manufacturer_id,omitempty" xml:"manufacturer_id,omitempty"`
	Notes           *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	OrderNumber     *param.Nullable[string]  `json:"order_number,omitempty" xml:"order_number,omitempty"`
	PurchaseCost    *param.Nullable[float64] `json:"purchase_cost,omitempty" xml:"purchase_cost,omitempty"`
	PurchaseDate    *param.Nullable[string]  `json:"purchase_date,omitempty" xml:"purchase_date,omitempty"`
	PurchaseOrder   *param.Nullable[string]  `json:"purchase_order,omitempty" xml:"purchase_order,omitempty"`
	Reassignable    *param.Nullable[bool]    `json:"reassignable,omitempty" xml:"reassignable,omitempty"`
	Seats           *param.Nullable[float64] `json:"seats,omitempty" xml:"seats,omitempty"`
	SupplierID      *param.Nullable[float64] `json:"supplier_id,omitempty" xml:"supplier_id,omitempty"`
	TerminationDate *param.Nullable[string]  `json:"termination_date,omitempty" xml:"termination_date,omitempty"`
}

func (s SnipeItRestAPISDKLicensesIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKLicensesIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKLicensesIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
