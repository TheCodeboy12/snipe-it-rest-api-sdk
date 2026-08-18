package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKCategoriesIDRequest1 struct {
	Name              *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	CategoryType      *param.Nullable[string] `json:"category_type,omitempty" xml:"category_type,omitempty"`
	UseDefaultEula    *param.Nullable[bool]   `json:"use_default_eula,omitempty" xml:"use_default_eula,omitempty"`
	RequireAcceptance *param.Nullable[bool]   `json:"require_acceptance,omitempty" xml:"require_acceptance,omitempty"`
	CheckinEmail      *param.Nullable[bool]   `json:"checkin_email,omitempty" xml:"checkin_email,omitempty"`
}

func (s SnipeItRestAPISDKCategoriesIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKCategoriesIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKCategoriesIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
