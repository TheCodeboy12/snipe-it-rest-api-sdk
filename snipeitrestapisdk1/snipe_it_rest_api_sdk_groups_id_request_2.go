package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKGroupsIDRequest2 struct {
	Name        *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Permissions *param.Nullable[string] `json:"permissions,omitempty" xml:"permissions,omitempty"`
}

func (s SnipeItRestAPISDKGroupsIDRequest2) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKGroupsIDRequest2 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKGroupsIDRequest2) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
