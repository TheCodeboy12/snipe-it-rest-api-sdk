package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type FieldsRequest struct {
	Name           *param.Nullable[string] `json:"name,omitempty" xml:"name,omitempty"`
	Element        *param.Nullable[string] `json:"element,omitempty" xml:"element,omitempty"`
	FieldValues    *param.Nullable[string] `json:"field_values,omitempty" xml:"field_values,omitempty"`
	ShowInEmail    *param.Nullable[bool]   `json:"show_in_email,omitempty" xml:"show_in_email,omitempty"`
	Format         *param.Nullable[string] `json:"format,omitempty" xml:"format,omitempty"`
	FieldEncrypted *param.Nullable[bool]   `json:"field_encrypted,omitempty" xml:"field_encrypted,omitempty"`
	HelpText       *param.Nullable[string] `json:"help_text,omitempty" xml:"help_text,omitempty"`
}

func (f FieldsRequest) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FieldsRequest to string"
	}
	return string(jsonData)
}

func (f *FieldsRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, f)
}
