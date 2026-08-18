package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type ModelsIDFilesRequest struct {
	File  *param.Nullable[string] `json:"file,omitempty" xml:"file,omitempty"`
	Notes *param.Nullable[string] `json:"notes,omitempty" xml:"notes,omitempty"`
}

func (m ModelsIDFilesRequest) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: ModelsIDFilesRequest to string"
	}
	return string(jsonData)
}

func (m *ModelsIDFilesRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, m)
}
