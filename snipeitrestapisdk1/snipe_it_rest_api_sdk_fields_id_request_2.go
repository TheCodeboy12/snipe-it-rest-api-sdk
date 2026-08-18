package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKFieldsIDRequest2 struct {
	Name    *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Element *param.Nullable[string] `json:"element,omitempty" xml:"element,omitempty"`
}

func (s SnipeItRestAPISDKFieldsIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKFieldsIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKFieldsIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
