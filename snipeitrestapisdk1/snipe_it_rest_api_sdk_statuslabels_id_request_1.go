package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type SnipeItRestAPISDKStatuslabelsIDRequest1 struct {
	Name         *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Type         *param.Nullable[string] `json:"type,omitempty" xml:"type,omitempty"`
	Notes        *param.Nullable[string] `json:"notes,omitempty" xml:"notes,omitempty"`
	Color        *param.Nullable[string] `json:"color,omitempty" xml:"color,omitempty"`
	ShowInNav    *param.Nullable[bool]   `json:"show_in_nav,omitempty" xml:"show_in_nav,omitempty"`
	DefaultLabel *param.Nullable[bool]   `json:"default_label,omitempty" xml:"default_label,omitempty"`
}

func (s SnipeItRestAPISDKStatuslabelsIDRequest1) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SnipeItRestAPISDKStatuslabelsIDRequest1 to string"
	}
	return string(jsonData)
}

func (s *SnipeItRestAPISDKStatuslabelsIDRequest1) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, s)
}
