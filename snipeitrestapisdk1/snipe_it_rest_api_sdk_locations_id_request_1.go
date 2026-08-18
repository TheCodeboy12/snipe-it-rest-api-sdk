package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKLocationsIDRequest1 struct {
	Name      *param.Nullable[string]  `json:"name,omitempty" xml:"name,omitempty"`
	Address   *param.Nullable[string]  `json:"address,omitempty" xml:"address,omitempty"`
	Address2  *param.Nullable[string]  `json:"address2,omitempty" xml:"address2,omitempty"`
	City      *param.Nullable[string]  `json:"city,omitempty" xml:"city,omitempty"`
	State     *param.Nullable[string]  `json:"state,omitempty" xml:"state,omitempty"`
	Country   *param.Nullable[string]  `json:"country,omitempty" xml:"country,omitempty"`
	Zip       *param.Nullable[string]  `json:"zip,omitempty" xml:"zip,omitempty"`
	LdapOu    *param.Nullable[string]  `json:"ldap_ou,omitempty" xml:"ldap_ou,omitempty"`
	Currency  *param.Nullable[string]  `json:"currency,omitempty" xml:"currency,omitempty"`
	ManagerID *param.Nullable[float64] `json:"manager_id,omitempty" xml:"manager_id,omitempty"`
	ParentID  *param.Nullable[float64] `json:"parent_id,omitempty" xml:"parent_id,omitempty"`
	CompanyID *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
}

func (s SnipeItRestAPISDKLocationsIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKLocationsIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKLocationsIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
