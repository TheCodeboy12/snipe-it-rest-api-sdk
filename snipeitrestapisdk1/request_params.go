package snipeitrestapisdk1

import (
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/param"
)

// PostAuditIDRequestParams holds the optional parameters for the API request.
type PostAuditIDRequestParams struct {
	LocationID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"location_id"`
	Note           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"note"`
	UpdateLocation *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"update_location"`
}

// HardwareBytagAssetTagRequestParams holds the optional parameters for the API request.
type HardwareBytagAssetTagRequestParams struct {
	Deleted *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"deleted"`
}

// HardwareByserialSerialRequestParams holds the optional parameters for the API request.
type HardwareByserialSerialRequestParams struct {
	Deleted *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"deleted"`
}

// HardwareRequestParams holds the optional parameters for the API request.
type HardwareRequestParams struct {
	Limit          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	OrderNumber    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order_number"`
	Sort           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	ModelID        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"model_id"`
	CategoryID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	ManufacturerID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"manufacturer_id"`
	CompanyID      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"company_id"`
	LocationID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"location_id"`
	Status         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"status"`
	StatusID       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"status_id"`
	AssignedTo     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"assigned_to"`
	AssignedType   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"assigned_type"`
	Filter         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"filter"`
}

// CompaniesRequestParams holds the optional parameters for the API request.
type CompaniesRequestParams struct {
	Name *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
}

// LocationsRequestParams holds the optional parameters for the API request.
type LocationsRequestParams struct {
	Name     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Limit    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Sort     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Address  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"address"`
	Address2 *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"address2"`
	City     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"city"`
	Zip      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"zip"`
	Country  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"country"`
}

// AccessoriesIDCheckedoutRequestParams holds the optional parameters for the API request.
type AccessoriesIDCheckedoutRequestParams struct {
	Limit  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
}

// AccessoriesIDCheckoutRequestParams holds the optional parameters for the API request.
type AccessoriesIDCheckoutRequestParams struct {
	Limit  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
}

// AccessoriesRequestParams holds the optional parameters for the API request.
type AccessoriesRequestParams struct {
	Limit       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	OrderNumber *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order_number"`
	Sort        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Expand      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"expand"`
}

// ConsumablesRequestParams holds the optional parameters for the API request.
type ConsumablesRequestParams struct {
	Name           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Limit          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	OrderNumber    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order_number"`
	Sort           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Expand         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"expand"`
	CategoryID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	CompanyID      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"company_id"`
	ManufacturerID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"manufacturer_id"`
}

// ComponentsRequestParams holds the optional parameters for the API request.
type ComponentsRequestParams struct {
	Name        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Limit       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	OrderNumber *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order_number"`
	Sort        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Expand      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"expand"`
}

// UsersIDAssetsRequestParams holds the optional parameters for the API request.
type UsersIDAssetsRequestParams struct {
	CategoryID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	ModelID    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"model_id"`
}

// UsersRequestParams holds the optional parameters for the API request.
type UsersRequestParams struct {
	Search           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Limit            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Sort             *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	FirstName        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"first_name"`
	LastName         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"last_name"`
	Username         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"username"`
	Email            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"email"`
	EmployeeNum      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"employee_num"`
	State            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"state"`
	Zip              *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"zip"`
	Country          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"country"`
	GroupID          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"group_id"`
	DepartmentID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"department_id"`
	CompanyID        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"company_id"`
	LocationID       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"location_id"`
	Deleted          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"deleted"`
	All              *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"all"`
	LdapImport       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"ldap_import"`
	AssetsCount      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"assets_count"`
	LicensesCount    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"licenses_count"`
	AccessoriesCount *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"accessories_count"`
	ConsumablesCount *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"consumables_count"`
	Remote           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"remote"`
	Vip              *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"vip"`
	StartDate        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"start_date"`
	EndDate          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"end_date"`
	Filter           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"filter"`
}

// StatuslabelsRequestParams holds the optional parameters for the API request.
type StatuslabelsRequestParams struct {
	Name       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Limit      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Sort       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	StatusType *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"status_type"`
}

// ModelsRequestParams holds the optional parameters for the API request.
type ModelsRequestParams struct {
	Limit          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Sort           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Name           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Notes          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"notes"`
	ModelNumber    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"model_number"`
	CategoryID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	DepreciationID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"depreciation_id"`
	Requestable    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"requestable"`
}

// LicensesRequestParams holds the optional parameters for the API request.
type LicensesRequestParams struct {
	Name           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	ProductKey     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"product_key"`
	Limit          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	OrderNumber    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order_number"`
	Sort           *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Expand         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"expand"`
	PurchaseOrder  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"purchase_order"`
	LicenseName    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"license_name"`
	LicenseEmail   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"license_email"`
	ManufacturerID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"manufacturer_id"`
	SupplierID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"supplier_id"`
	CategoryID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	DepreciationID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"depreciation_id"`
	Maintained     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"maintained"`
	Deleted        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"deleted"`
}

// CategoriesRequestParams holds the optional parameters for the API request.
type CategoriesRequestParams struct {
	Name              *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Limit             *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search            *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Sort              *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order             *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	CategoryID        *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_id"`
	CategoryType      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"category_type"`
	UseDefaultEula    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"use_default_eula"`
	RequireAcceptance *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"require_acceptance"`
	CheckinEmail      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"checkin_email"`
}

// ManufacturersRequestParams holds the optional parameters for the API request.
type ManufacturersRequestParams struct {
	Name         *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	URL          *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"url"`
	SupportURL   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"support_url"`
	SupportPhone *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"support_phone"`
	SupportEmail *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"support_email"`
}

// SuppliersRequestParams holds the optional parameters for the API request.
type SuppliersRequestParams struct {
	Name     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	Address  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"address"`
	Address2 *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"address2"`
	City     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"city"`
	Zip      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"zip"`
	Country  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"country"`
	Fax      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"fax"`
	Email    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"email"`
	URL      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"url"`
	Notes    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"notes"`
}

// MaintenancesRequestParams holds the optional parameters for the API request.
type MaintenancesRequestParams struct {
	Limit   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	Sort    *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
	Order   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	AssetID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"asset_id"`
}

// DepartmentsRequestParams holds the optional parameters for the API request.
type DepartmentsRequestParams struct {
	Name       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
	CompanyID  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"company_id"`
	ManagerID  *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"manager_id"`
	LocationID *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"location_id"`
}

// GroupsRequestParams holds the optional parameters for the API request.
type GroupsRequestParams struct {
	Name *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"name"`
}

// ReportsActivityRequestParams holds the optional parameters for the API request.
type ReportsActivityRequestParams struct {
	Limit      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"limit"`
	Offset     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"offset"`
	Search     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"search"`
	TargetType *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"target_type"`
	TargetID   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"target_id"`
	ItemType   *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"item_type"`
	ItemID     *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"item_id"`
	ActionType *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"action_type"`
	Order      *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"order"`
	Sort       *param.Nullable[string] `explode:"true" serializationStyle:"form" queryParam:"sort"`
}
