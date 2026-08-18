package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKCompaniesIDRequest1 struct {
	Name *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
}

func (s SnipeItRestAPISDKCompaniesIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKCompaniesIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKCompaniesIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
