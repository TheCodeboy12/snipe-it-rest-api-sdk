package snipeitrestapisdk1

import (
	"encoding/json"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/unmarshal"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

type UsersRequest struct {
	FirstName            *param.Nullable[string]  `json:"first_name,omitempty" xml:"first_name,omitempty"`
	Username             *param.Nullable[string]  `json:"username,omitempty" xml:"username,omitempty"`
	Password             *param.Nullable[string]  `json:"password,omitempty" xml:"password,omitempty"`
	PasswordConfirmation *param.Nullable[string]  `json:"password_confirmation,omitempty" xml:"password_confirmation,omitempty"`
	LastName             *param.Nullable[string]  `json:"last_name,omitempty" xml:"last_name,omitempty"`
	Email                *param.Nullable[string]  `json:"email,omitempty" xml:"email,omitempty"`
	Permissions          *param.Nullable[string]  `json:"permissions,omitempty" xml:"permissions,omitempty"`
	Activated            *param.Nullable[bool]    `json:"activated,omitempty" xml:"activated,omitempty"`
	Phone                *param.Nullable[string]  `json:"phone,omitempty" xml:"phone,omitempty"`
	Jobtitle             *param.Nullable[string]  `json:"jobtitle,omitempty" xml:"jobtitle,omitempty"`
	ManagerID            *param.Nullable[float64] `json:"manager_id,omitempty" xml:"manager_id,omitempty"`
	EmployeeNum          *param.Nullable[string]  `json:"employee_num,omitempty" xml:"employee_num,omitempty"`
	Notes                *param.Nullable[string]  `json:"notes,omitempty" xml:"notes,omitempty"`
	CompanyID            *param.Nullable[float64] `json:"company_id,omitempty" xml:"company_id,omitempty"`
	TwoFactorEnrolled    *param.Nullable[bool]    `json:"two_factor_enrolled,omitempty" xml:"two_factor_enrolled,omitempty"`
	TwoFactorOptin       *param.Nullable[bool]    `json:"two_factor_optin,omitempty" xml:"two_factor_optin,omitempty"`
	DepartmentID         *param.Nullable[float64] `json:"department_id,omitempty" xml:"department_id,omitempty"`
	LocationID           *param.Nullable[float64] `json:"location_id,omitempty" xml:"location_id,omitempty"`
	Remote               *param.Nullable[bool]    `json:"remote,omitempty" xml:"remote,omitempty"`
	Groups               *param.Nullable[any]     `json:"groups,omitempty" xml:"groups,omitempty"`
	AutoassignLicenses   *param.Nullable[bool]    `json:"autoassign_licenses,omitempty" xml:"autoassign_licenses,omitempty"`
	Vip                  *param.Nullable[bool]    `json:"vip,omitempty" xml:"vip,omitempty"`
	StartDate            *param.Nullable[string]  `json:"start_date,omitempty" xml:"start_date,omitempty"`
	EndDate              *param.Nullable[string]  `json:"end_date,omitempty" xml:"end_date,omitempty"`
}

func (u UsersRequest) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UsersRequest to string"
	}
	return string(jsonData)
}

func (u *UsersRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, u)
}
