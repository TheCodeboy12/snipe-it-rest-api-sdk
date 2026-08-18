package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type GroupsRequest struct {
	Name        *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Permissions *param.Nullable[string] `json:"permissions,omitempty" xml:"permissions,omitempty"`
}

func (g GroupsRequest) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GroupsRequest to string"
	}
	return string(jsonData)
}

func (g *GroupsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, g)
}
