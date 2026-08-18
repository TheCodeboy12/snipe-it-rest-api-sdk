package snipeitrestapisdk1

import (
	"context"
	restClient "github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest/hooks"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/clients/rest/httptransport"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/internal/configmanager"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/sharedmodels"
	"github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdkconfig"
	"time"
)

// Service provides methods to interact with SnipeItRestAPISDK1-related API endpoints.
// It uses a configuration manager for settings and supports custom hooks for request/response interception.
type Service struct {
	manager                           *configmanager.ConfigManager
	hook                              hooks.Hook
	hardwareIDCheckoutConfig          []snipeitrestapisdkconfig.RequestOption
	hardwareIDCheckinConfig           []snipeitrestapisdkconfig.RequestOption
	hardwareIDLicensesConfig          []snipeitrestapisdkconfig.RequestOption
	hardwareIDFilesFileIDConfig       []snipeitrestapisdkconfig.RequestOption
	hardwareIDFilesFileID1Config      []snipeitrestapisdkconfig.RequestOption
	hardwareIDFilesConfig             []snipeitrestapisdkconfig.RequestOption
	hardwareIDFiles1Config            []snipeitrestapisdkconfig.RequestOption
	postAuditIDConfig                 []snipeitrestapisdkconfig.RequestOption
	hardwareIDConfig                  []snipeitrestapisdkconfig.RequestOption
	hardwareID1Config                 []snipeitrestapisdkconfig.RequestOption
	hardwareID2Config                 []snipeitrestapisdkconfig.RequestOption
	hardwareID3Config                 []snipeitrestapisdkconfig.RequestOption
	hardwareBytagAssetTagConfig       []snipeitrestapisdkconfig.RequestOption
	hardwareByserialSerialConfig      []snipeitrestapisdkconfig.RequestOption
	hardwareAuditDueConfig            []snipeitrestapisdkconfig.RequestOption
	hardwareAuditOverdueConfig        []snipeitrestapisdkconfig.RequestOption
	hardwareAuditConfig               []snipeitrestapisdkconfig.RequestOption
	hardwareIDRestoreConfig           []snipeitrestapisdkconfig.RequestOption
	hardwareConfig                    []snipeitrestapisdkconfig.RequestOption
	hardware1Config                   []snipeitrestapisdkconfig.RequestOption
	fieldsIDAssociateConfig           []snipeitrestapisdkconfig.RequestOption
	fieldsIDDisassociateConfig        []snipeitrestapisdkconfig.RequestOption
	fieldsIDConfig                    []snipeitrestapisdkconfig.RequestOption
	fieldsID1Config                   []snipeitrestapisdkconfig.RequestOption
	fieldsID2Config                   []snipeitrestapisdkconfig.RequestOption
	fieldsID3Config                   []snipeitrestapisdkconfig.RequestOption
	fieldsConfig                      []snipeitrestapisdkconfig.RequestOption
	fields1Config                     []snipeitrestapisdkconfig.RequestOption
	fieldsetsIDFieldsConfig           []snipeitrestapisdkconfig.RequestOption
	fieldsetsIDConfig                 []snipeitrestapisdkconfig.RequestOption
	fieldsetsID1Config                []snipeitrestapisdkconfig.RequestOption
	fieldsetsID2Config                []snipeitrestapisdkconfig.RequestOption
	fieldsetsConfig                   []snipeitrestapisdkconfig.RequestOption
	fieldsets1Config                  []snipeitrestapisdkconfig.RequestOption
	companiesIDConfig                 []snipeitrestapisdkconfig.RequestOption
	companiesID1Config                []snipeitrestapisdkconfig.RequestOption
	companiesID2Config                []snipeitrestapisdkconfig.RequestOption
	companiesID3Config                []snipeitrestapisdkconfig.RequestOption
	companiesConfig                   []snipeitrestapisdkconfig.RequestOption
	companies1Config                  []snipeitrestapisdkconfig.RequestOption
	locationsIDConfig                 []snipeitrestapisdkconfig.RequestOption
	locationsID1Config                []snipeitrestapisdkconfig.RequestOption
	locationsID2Config                []snipeitrestapisdkconfig.RequestOption
	locationsID3Config                []snipeitrestapisdkconfig.RequestOption
	locationsConfig                   []snipeitrestapisdkconfig.RequestOption
	locations1Config                  []snipeitrestapisdkconfig.RequestOption
	accessoriesIDCheckedoutConfig     []snipeitrestapisdkconfig.RequestOption
	accessoriesIDCheckinConfig        []snipeitrestapisdkconfig.RequestOption
	accessoriesIDCheckoutConfig       []snipeitrestapisdkconfig.RequestOption
	accessoriesIDConfig               []snipeitrestapisdkconfig.RequestOption
	accessoriesID1Config              []snipeitrestapisdkconfig.RequestOption
	accessoriesID2Config              []snipeitrestapisdkconfig.RequestOption
	accessoriesID3Config              []snipeitrestapisdkconfig.RequestOption
	accessoriesConfig                 []snipeitrestapisdkconfig.RequestOption
	accessories1Config                []snipeitrestapisdkconfig.RequestOption
	consumablesIDCheckoutConfig       []snipeitrestapisdkconfig.RequestOption
	consumableUsersConfig             []snipeitrestapisdkconfig.RequestOption
	getNewEndpointConfig              []snipeitrestapisdkconfig.RequestOption
	consumablesIDConfig               []snipeitrestapisdkconfig.RequestOption
	consumablesID1Config              []snipeitrestapisdkconfig.RequestOption
	consumablesID2Config              []snipeitrestapisdkconfig.RequestOption
	consumablesID3Config              []snipeitrestapisdkconfig.RequestOption
	consumablesConfig                 []snipeitrestapisdkconfig.RequestOption
	consumables1Config                []snipeitrestapisdkconfig.RequestOption
	componentsIDAssetsConfig          []snipeitrestapisdkconfig.RequestOption
	componentsIDCheckoutConfig        []snipeitrestapisdkconfig.RequestOption
	componentsIDCheckinConfig         []snipeitrestapisdkconfig.RequestOption
	componentsIDConfig                []snipeitrestapisdkconfig.RequestOption
	componentsID1Config               []snipeitrestapisdkconfig.RequestOption
	componentsID2Config               []snipeitrestapisdkconfig.RequestOption
	componentsID3Config               []snipeitrestapisdkconfig.RequestOption
	componentsConfig                  []snipeitrestapisdkconfig.RequestOption
	components1Config                 []snipeitrestapisdkconfig.RequestOption
	usersIDRestoreConfig              []snipeitrestapisdkconfig.RequestOption
	usersIDAssetsConfig               []snipeitrestapisdkconfig.RequestOption
	usersIDAccessoriesConfig          []snipeitrestapisdkconfig.RequestOption
	usersIDLicensesConfig             []snipeitrestapisdkconfig.RequestOption
	usersIDEulasConfig                []snipeitrestapisdkconfig.RequestOption
	usersIDConfig                     []snipeitrestapisdkconfig.RequestOption
	usersID1Config                    []snipeitrestapisdkconfig.RequestOption
	usersID2Config                    []snipeitrestapisdkconfig.RequestOption
	usersID3Config                    []snipeitrestapisdkconfig.RequestOption
	usersMeConfig                     []snipeitrestapisdkconfig.RequestOption
	usersConfig                       []snipeitrestapisdkconfig.RequestOption
	users1Config                      []snipeitrestapisdkconfig.RequestOption
	statuslabelsIDAssetlistConfig     []snipeitrestapisdkconfig.RequestOption
	statuslabelsIDConfig              []snipeitrestapisdkconfig.RequestOption
	statuslabelsID1Config             []snipeitrestapisdkconfig.RequestOption
	statuslabelsID2Config             []snipeitrestapisdkconfig.RequestOption
	statuslabelsID3Config             []snipeitrestapisdkconfig.RequestOption
	statuslabelsConfig                []snipeitrestapisdkconfig.RequestOption
	statuslabels1Config               []snipeitrestapisdkconfig.RequestOption
	modelsIDFilesFileIDConfig         []snipeitrestapisdkconfig.RequestOption
	modelsIDFilesConfig               []snipeitrestapisdkconfig.RequestOption
	modelsIDFiles1Config              []snipeitrestapisdkconfig.RequestOption
	modelsIDConfig                    []snipeitrestapisdkconfig.RequestOption
	modelsID1Config                   []snipeitrestapisdkconfig.RequestOption
	modelsID2Config                   []snipeitrestapisdkconfig.RequestOption
	modelsID3Config                   []snipeitrestapisdkconfig.RequestOption
	modelsConfig                      []snipeitrestapisdkconfig.RequestOption
	models1Config                     []snipeitrestapisdkconfig.RequestOption
	licensesIDSeatsSeatIDConfig       []snipeitrestapisdkconfig.RequestOption
	licensesIDSeatsSeatID1Config      []snipeitrestapisdkconfig.RequestOption
	licensesIDSeatsSeatID2Config      []snipeitrestapisdkconfig.RequestOption
	licensesIDSeatsConfig             []snipeitrestapisdkconfig.RequestOption
	licensesIDConfig                  []snipeitrestapisdkconfig.RequestOption
	licensesID1Config                 []snipeitrestapisdkconfig.RequestOption
	licensesID2Config                 []snipeitrestapisdkconfig.RequestOption
	licensesID3Config                 []snipeitrestapisdkconfig.RequestOption
	licensesConfig                    []snipeitrestapisdkconfig.RequestOption
	licenses1Config                   []snipeitrestapisdkconfig.RequestOption
	categoriesIDConfig                []snipeitrestapisdkconfig.RequestOption
	categoriesID1Config               []snipeitrestapisdkconfig.RequestOption
	categoriesID2Config               []snipeitrestapisdkconfig.RequestOption
	categoriesID3Config               []snipeitrestapisdkconfig.RequestOption
	categoriesConfig                  []snipeitrestapisdkconfig.RequestOption
	categories1Config                 []snipeitrestapisdkconfig.RequestOption
	manufacturersIDConfig             []snipeitrestapisdkconfig.RequestOption
	manufacturersID1Config            []snipeitrestapisdkconfig.RequestOption
	manufacturersID2Config            []snipeitrestapisdkconfig.RequestOption
	manufacturersID3Config            []snipeitrestapisdkconfig.RequestOption
	manufacturersConfig               []snipeitrestapisdkconfig.RequestOption
	manufacturers1Config              []snipeitrestapisdkconfig.RequestOption
	suppliersIDConfig                 []snipeitrestapisdkconfig.RequestOption
	suppliersConfig                   []snipeitrestapisdkconfig.RequestOption
	maintenancesIDConfig              []snipeitrestapisdkconfig.RequestOption
	maintenancesID1Config             []snipeitrestapisdkconfig.RequestOption
	maintenancesID2Config             []snipeitrestapisdkconfig.RequestOption
	maintenancesConfig                []snipeitrestapisdkconfig.RequestOption
	maintenances1Config               []snipeitrestapisdkconfig.RequestOption
	departmentsIDConfig               []snipeitrestapisdkconfig.RequestOption
	departmentsID1Config              []snipeitrestapisdkconfig.RequestOption
	departmentsID2Config              []snipeitrestapisdkconfig.RequestOption
	departmentsID3Config              []snipeitrestapisdkconfig.RequestOption
	departmentsConfig                 []snipeitrestapisdkconfig.RequestOption
	departments1Config                []snipeitrestapisdkconfig.RequestOption
	groupsIDConfig                    []snipeitrestapisdkconfig.RequestOption
	groupsID1Config                   []snipeitrestapisdkconfig.RequestOption
	groupsID2Config                   []snipeitrestapisdkconfig.RequestOption
	groupsID3Config                   []snipeitrestapisdkconfig.RequestOption
	groupsConfig                      []snipeitrestapisdkconfig.RequestOption
	groups1Config                     []snipeitrestapisdkconfig.RequestOption
	settingsBackupsDownloadFileConfig []snipeitrestapisdkconfig.RequestOption
	settingsBackupsConfig             []snipeitrestapisdkconfig.RequestOption
	reportsActivityConfig             []snipeitrestapisdkconfig.RequestOption
}

func NewService() *Service {
	return &Service{
		manager: configmanager.NewConfigManager(snipeitrestapisdkconfig.Config{}),
	}
}

// WithConfigManager sets the configuration manager for this service.
// Returns the service instance for method chaining.
func (api *Service) WithConfigManager(manager *configmanager.ConfigManager) *Service {
	api.manager = manager
	return api
}

// WithHook sets a custom hook for request/response interception.
// Returns the service instance for method chaining.
func (api *Service) WithHook(hook hooks.Hook) *Service {
	api.hook = hook
	return api
}

func (api *Service) config() *snipeitrestapisdkconfig.Config {
	return api.manager.GetSnipeItRestAPISDK1()
}

func (api *Service) getHook() hooks.Hook {
	return api.hook
}

func (api *Service) SetBaseURL(baseURL string) {
	config := api.config()
	config.SetBaseURL(baseURL)
}

func (api *Service) SetTimeout(timeout time.Duration) {
	config := api.config()
	config.SetTimeout(timeout)
}

func (api *Service) SetAccessToken(accessToken string) {
	config := api.config()
	config.SetAccessToken(accessToken)
}

// SetHardwareIDCheckoutConfig sets method-level configuration for HardwareIDCheckout.
// Options are applied to every future call to HardwareIDCheckout and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDCheckoutConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDCheckoutConfig = opts
	return api
}

// SetHardwareIDCheckinConfig sets method-level configuration for HardwareIDCheckin.
// Options are applied to every future call to HardwareIDCheckin and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDCheckinConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDCheckinConfig = opts
	return api
}

// SetHardwareIDLicensesConfig sets method-level configuration for HardwareIDLicenses.
// Options are applied to every future call to HardwareIDLicenses and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDLicensesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDLicensesConfig = opts
	return api
}

// SetHardwareIDFilesFileIDConfig sets method-level configuration for HardwareIDFilesFileID.
// Options are applied to every future call to HardwareIDFilesFileID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDFilesFileIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDFilesFileIDConfig = opts
	return api
}

// SetHardwareIDFilesFileID1Config sets method-level configuration for HardwareIDFilesFileID1.
// Options are applied to every future call to HardwareIDFilesFileID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDFilesFileID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDFilesFileID1Config = opts
	return api
}

// SetHardwareIDFilesConfig sets method-level configuration for HardwareIDFiles.
// Options are applied to every future call to HardwareIDFiles and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDFilesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDFilesConfig = opts
	return api
}

// SetHardwareIDFiles1Config sets method-level configuration for HardwareIDFiles1.
// Options are applied to every future call to HardwareIDFiles1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDFiles1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDFiles1Config = opts
	return api
}

// SetPostAuditIDConfig sets method-level configuration for PostAuditID.
// Options are applied to every future call to PostAuditID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetPostAuditIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.postAuditIDConfig = opts
	return api
}

// SetHardwareIDConfig sets method-level configuration for HardwareID.
// Options are applied to every future call to HardwareID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDConfig = opts
	return api
}

// SetHardwareID1Config sets method-level configuration for HardwareID1.
// Options are applied to every future call to HardwareID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareID1Config = opts
	return api
}

// SetHardwareID2Config sets method-level configuration for HardwareID2.
// Options are applied to every future call to HardwareID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareID2Config = opts
	return api
}

// SetHardwareID3Config sets method-level configuration for HardwareID3.
// Options are applied to every future call to HardwareID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareID3Config = opts
	return api
}

// SetHardwareBytagAssetTagConfig sets method-level configuration for HardwareBytagAssetTag.
// Options are applied to every future call to HardwareBytagAssetTag and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareBytagAssetTagConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareBytagAssetTagConfig = opts
	return api
}

// SetHardwareByserialSerialConfig sets method-level configuration for HardwareByserialSerial.
// Options are applied to every future call to HardwareByserialSerial and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareByserialSerialConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareByserialSerialConfig = opts
	return api
}

// SetHardwareAuditDueConfig sets method-level configuration for HardwareAuditDue.
// Options are applied to every future call to HardwareAuditDue and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareAuditDueConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareAuditDueConfig = opts
	return api
}

// SetHardwareAuditOverdueConfig sets method-level configuration for HardwareAuditOverdue.
// Options are applied to every future call to HardwareAuditOverdue and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareAuditOverdueConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareAuditOverdueConfig = opts
	return api
}

// SetHardwareAuditConfig sets method-level configuration for HardwareAudit.
// Options are applied to every future call to HardwareAudit and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareAuditConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareAuditConfig = opts
	return api
}

// SetHardwareIDRestoreConfig sets method-level configuration for HardwareIDRestore.
// Options are applied to every future call to HardwareIDRestore and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareIDRestoreConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareIDRestoreConfig = opts
	return api
}

// SetHardwareConfig sets method-level configuration for Hardware.
// Options are applied to every future call to Hardware and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardwareConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardwareConfig = opts
	return api
}

// SetHardware1Config sets method-level configuration for Hardware1.
// Options are applied to every future call to Hardware1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetHardware1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.hardware1Config = opts
	return api
}

// SetFieldsIDAssociateConfig sets method-level configuration for FieldsIDAssociate.
// Options are applied to every future call to FieldsIDAssociate and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsIDAssociateConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsIDAssociateConfig = opts
	return api
}

// SetFieldsIDDisassociateConfig sets method-level configuration for FieldsIDDisassociate.
// Options are applied to every future call to FieldsIDDisassociate and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsIDDisassociateConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsIDDisassociateConfig = opts
	return api
}

// SetFieldsIDConfig sets method-level configuration for FieldsID.
// Options are applied to every future call to FieldsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsIDConfig = opts
	return api
}

// SetFieldsID1Config sets method-level configuration for FieldsID1.
// Options are applied to every future call to FieldsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsID1Config = opts
	return api
}

// SetFieldsID2Config sets method-level configuration for FieldsID2.
// Options are applied to every future call to FieldsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsID2Config = opts
	return api
}

// SetFieldsID3Config sets method-level configuration for FieldsID3.
// Options are applied to every future call to FieldsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsID3Config = opts
	return api
}

// SetFieldsConfig sets method-level configuration for Fields.
// Options are applied to every future call to Fields and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsConfig = opts
	return api
}

// SetFields1Config sets method-level configuration for Fields1.
// Options are applied to every future call to Fields1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFields1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fields1Config = opts
	return api
}

// SetFieldsetsIDFieldsConfig sets method-level configuration for FieldsetsIDFields.
// Options are applied to every future call to FieldsetsIDFields and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsetsIDFieldsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsetsIDFieldsConfig = opts
	return api
}

// SetFieldsetsIDConfig sets method-level configuration for FieldsetsID.
// Options are applied to every future call to FieldsetsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsetsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsetsIDConfig = opts
	return api
}

// SetFieldsetsID1Config sets method-level configuration for FieldsetsID1.
// Options are applied to every future call to FieldsetsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsetsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsetsID1Config = opts
	return api
}

// SetFieldsetsID2Config sets method-level configuration for FieldsetsID2.
// Options are applied to every future call to FieldsetsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsetsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsetsID2Config = opts
	return api
}

// SetFieldsetsConfig sets method-level configuration for Fieldsets.
// Options are applied to every future call to Fieldsets and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsetsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsetsConfig = opts
	return api
}

// SetFieldsets1Config sets method-level configuration for Fieldsets1.
// Options are applied to every future call to Fieldsets1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetFieldsets1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.fieldsets1Config = opts
	return api
}

// SetCompaniesIDConfig sets method-level configuration for CompaniesID.
// Options are applied to every future call to CompaniesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompaniesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companiesIDConfig = opts
	return api
}

// SetCompaniesID1Config sets method-level configuration for CompaniesID1.
// Options are applied to every future call to CompaniesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompaniesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companiesID1Config = opts
	return api
}

// SetCompaniesID2Config sets method-level configuration for CompaniesID2.
// Options are applied to every future call to CompaniesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompaniesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companiesID2Config = opts
	return api
}

// SetCompaniesID3Config sets method-level configuration for CompaniesID3.
// Options are applied to every future call to CompaniesID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompaniesID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companiesID3Config = opts
	return api
}

// SetCompaniesConfig sets method-level configuration for Companies.
// Options are applied to every future call to Companies and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompaniesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companiesConfig = opts
	return api
}

// SetCompanies1Config sets method-level configuration for Companies1.
// Options are applied to every future call to Companies1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCompanies1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.companies1Config = opts
	return api
}

// SetLocationsIDConfig sets method-level configuration for LocationsID.
// Options are applied to every future call to LocationsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocationsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locationsIDConfig = opts
	return api
}

// SetLocationsID1Config sets method-level configuration for LocationsID1.
// Options are applied to every future call to LocationsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocationsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locationsID1Config = opts
	return api
}

// SetLocationsID2Config sets method-level configuration for LocationsID2.
// Options are applied to every future call to LocationsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocationsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locationsID2Config = opts
	return api
}

// SetLocationsID3Config sets method-level configuration for LocationsID3.
// Options are applied to every future call to LocationsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocationsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locationsID3Config = opts
	return api
}

// SetLocationsConfig sets method-level configuration for Locations.
// Options are applied to every future call to Locations and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocationsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locationsConfig = opts
	return api
}

// SetLocations1Config sets method-level configuration for Locations1.
// Options are applied to every future call to Locations1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLocations1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.locations1Config = opts
	return api
}

// SetAccessoriesIDCheckedoutConfig sets method-level configuration for AccessoriesIDCheckedout.
// Options are applied to every future call to AccessoriesIDCheckedout and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesIDCheckedoutConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesIDCheckedoutConfig = opts
	return api
}

// SetAccessoriesIDCheckinConfig sets method-level configuration for AccessoriesIDCheckin.
// Options are applied to every future call to AccessoriesIDCheckin and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesIDCheckinConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesIDCheckinConfig = opts
	return api
}

// SetAccessoriesIDCheckoutConfig sets method-level configuration for AccessoriesIDCheckout.
// Options are applied to every future call to AccessoriesIDCheckout and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesIDCheckoutConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesIDCheckoutConfig = opts
	return api
}

// SetAccessoriesIDConfig sets method-level configuration for AccessoriesID.
// Options are applied to every future call to AccessoriesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesIDConfig = opts
	return api
}

// SetAccessoriesID1Config sets method-level configuration for AccessoriesID1.
// Options are applied to every future call to AccessoriesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesID1Config = opts
	return api
}

// SetAccessoriesID2Config sets method-level configuration for AccessoriesID2.
// Options are applied to every future call to AccessoriesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesID2Config = opts
	return api
}

// SetAccessoriesID3Config sets method-level configuration for AccessoriesID3.
// Options are applied to every future call to AccessoriesID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesID3Config = opts
	return api
}

// SetAccessoriesConfig sets method-level configuration for Accessories.
// Options are applied to every future call to Accessories and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessoriesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessoriesConfig = opts
	return api
}

// SetAccessories1Config sets method-level configuration for Accessories1.
// Options are applied to every future call to Accessories1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetAccessories1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.accessories1Config = opts
	return api
}

// SetConsumablesIDCheckoutConfig sets method-level configuration for ConsumablesIDCheckout.
// Options are applied to every future call to ConsumablesIDCheckout and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesIDCheckoutConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesIDCheckoutConfig = opts
	return api
}

// SetConsumableUsersConfig sets method-level configuration for ConsumableUsers.
// Options are applied to every future call to ConsumableUsers and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumableUsersConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumableUsersConfig = opts
	return api
}

// SetGetNewEndpointConfig sets method-level configuration for GetNewEndpoint.
// Options are applied to every future call to GetNewEndpoint and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGetNewEndpointConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.getNewEndpointConfig = opts
	return api
}

// SetConsumablesIDConfig sets method-level configuration for ConsumablesID.
// Options are applied to every future call to ConsumablesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesIDConfig = opts
	return api
}

// SetConsumablesID1Config sets method-level configuration for ConsumablesID1.
// Options are applied to every future call to ConsumablesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesID1Config = opts
	return api
}

// SetConsumablesID2Config sets method-level configuration for ConsumablesID2.
// Options are applied to every future call to ConsumablesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesID2Config = opts
	return api
}

// SetConsumablesID3Config sets method-level configuration for ConsumablesID3.
// Options are applied to every future call to ConsumablesID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesID3Config = opts
	return api
}

// SetConsumablesConfig sets method-level configuration for Consumables.
// Options are applied to every future call to Consumables and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumablesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumablesConfig = opts
	return api
}

// SetConsumables1Config sets method-level configuration for Consumables1.
// Options are applied to every future call to Consumables1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetConsumables1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.consumables1Config = opts
	return api
}

// SetComponentsIDAssetsConfig sets method-level configuration for ComponentsIDAssets.
// Options are applied to every future call to ComponentsIDAssets and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsIDAssetsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsIDAssetsConfig = opts
	return api
}

// SetComponentsIDCheckoutConfig sets method-level configuration for ComponentsIDCheckout.
// Options are applied to every future call to ComponentsIDCheckout and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsIDCheckoutConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsIDCheckoutConfig = opts
	return api
}

// SetComponentsIDCheckinConfig sets method-level configuration for ComponentsIDCheckin.
// Options are applied to every future call to ComponentsIDCheckin and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsIDCheckinConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsIDCheckinConfig = opts
	return api
}

// SetComponentsIDConfig sets method-level configuration for ComponentsID.
// Options are applied to every future call to ComponentsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsIDConfig = opts
	return api
}

// SetComponentsID1Config sets method-level configuration for ComponentsID1.
// Options are applied to every future call to ComponentsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsID1Config = opts
	return api
}

// SetComponentsID2Config sets method-level configuration for ComponentsID2.
// Options are applied to every future call to ComponentsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsID2Config = opts
	return api
}

// SetComponentsID3Config sets method-level configuration for ComponentsID3.
// Options are applied to every future call to ComponentsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsID3Config = opts
	return api
}

// SetComponentsConfig sets method-level configuration for Components.
// Options are applied to every future call to Components and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponentsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.componentsConfig = opts
	return api
}

// SetComponents1Config sets method-level configuration for Components1.
// Options are applied to every future call to Components1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetComponents1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.components1Config = opts
	return api
}

// SetUsersIDRestoreConfig sets method-level configuration for UsersIDRestore.
// Options are applied to every future call to UsersIDRestore and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDRestoreConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDRestoreConfig = opts
	return api
}

// SetUsersIDAssetsConfig sets method-level configuration for UsersIDAssets.
// Options are applied to every future call to UsersIDAssets and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDAssetsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDAssetsConfig = opts
	return api
}

// SetUsersIDAccessoriesConfig sets method-level configuration for UsersIDAccessories.
// Options are applied to every future call to UsersIDAccessories and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDAccessoriesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDAccessoriesConfig = opts
	return api
}

// SetUsersIDLicensesConfig sets method-level configuration for UsersIDLicenses.
// Options are applied to every future call to UsersIDLicenses and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDLicensesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDLicensesConfig = opts
	return api
}

// SetUsersIDEulasConfig sets method-level configuration for UsersIDEulas.
// Options are applied to every future call to UsersIDEulas and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDEulasConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDEulasConfig = opts
	return api
}

// SetUsersIDConfig sets method-level configuration for UsersID.
// Options are applied to every future call to UsersID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersIDConfig = opts
	return api
}

// SetUsersID1Config sets method-level configuration for UsersID1.
// Options are applied to every future call to UsersID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersID1Config = opts
	return api
}

// SetUsersID2Config sets method-level configuration for UsersID2.
// Options are applied to every future call to UsersID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersID2Config = opts
	return api
}

// SetUsersID3Config sets method-level configuration for UsersID3.
// Options are applied to every future call to UsersID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersID3Config = opts
	return api
}

// SetUsersMeConfig sets method-level configuration for UsersMe.
// Options are applied to every future call to UsersMe and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersMeConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersMeConfig = opts
	return api
}

// SetUsersConfig sets method-level configuration for Users.
// Options are applied to every future call to Users and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsersConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.usersConfig = opts
	return api
}

// SetUsers1Config sets method-level configuration for Users1.
// Options are applied to every future call to Users1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetUsers1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.users1Config = opts
	return api
}

// SetStatuslabelsIDAssetlistConfig sets method-level configuration for StatuslabelsIDAssetlist.
// Options are applied to every future call to StatuslabelsIDAssetlist and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsIDAssetlistConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsIDAssetlistConfig = opts
	return api
}

// SetStatuslabelsIDConfig sets method-level configuration for StatuslabelsID.
// Options are applied to every future call to StatuslabelsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsIDConfig = opts
	return api
}

// SetStatuslabelsID1Config sets method-level configuration for StatuslabelsID1.
// Options are applied to every future call to StatuslabelsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsID1Config = opts
	return api
}

// SetStatuslabelsID2Config sets method-level configuration for StatuslabelsID2.
// Options are applied to every future call to StatuslabelsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsID2Config = opts
	return api
}

// SetStatuslabelsID3Config sets method-level configuration for StatuslabelsID3.
// Options are applied to every future call to StatuslabelsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsID3Config = opts
	return api
}

// SetStatuslabelsConfig sets method-level configuration for Statuslabels.
// Options are applied to every future call to Statuslabels and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabelsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabelsConfig = opts
	return api
}

// SetStatuslabels1Config sets method-level configuration for Statuslabels1.
// Options are applied to every future call to Statuslabels1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetStatuslabels1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.statuslabels1Config = opts
	return api
}

// SetModelsIDFilesFileIDConfig sets method-level configuration for ModelsIDFilesFileID.
// Options are applied to every future call to ModelsIDFilesFileID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsIDFilesFileIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsIDFilesFileIDConfig = opts
	return api
}

// SetModelsIDFilesConfig sets method-level configuration for ModelsIDFiles.
// Options are applied to every future call to ModelsIDFiles and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsIDFilesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsIDFilesConfig = opts
	return api
}

// SetModelsIDFiles1Config sets method-level configuration for ModelsIDFiles1.
// Options are applied to every future call to ModelsIDFiles1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsIDFiles1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsIDFiles1Config = opts
	return api
}

// SetModelsIDConfig sets method-level configuration for ModelsID.
// Options are applied to every future call to ModelsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsIDConfig = opts
	return api
}

// SetModelsID1Config sets method-level configuration for ModelsID1.
// Options are applied to every future call to ModelsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsID1Config = opts
	return api
}

// SetModelsID2Config sets method-level configuration for ModelsID2.
// Options are applied to every future call to ModelsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsID2Config = opts
	return api
}

// SetModelsID3Config sets method-level configuration for ModelsID3.
// Options are applied to every future call to ModelsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsID3Config = opts
	return api
}

// SetModelsConfig sets method-level configuration for Models.
// Options are applied to every future call to Models and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModelsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.modelsConfig = opts
	return api
}

// SetModels1Config sets method-level configuration for Models1.
// Options are applied to every future call to Models1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetModels1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.models1Config = opts
	return api
}

// SetLicensesIDSeatsSeatIDConfig sets method-level configuration for LicensesIDSeatsSeatID.
// Options are applied to every future call to LicensesIDSeatsSeatID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesIDSeatsSeatIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesIDSeatsSeatIDConfig = opts
	return api
}

// SetLicensesIDSeatsSeatID1Config sets method-level configuration for LicensesIDSeatsSeatID1.
// Options are applied to every future call to LicensesIDSeatsSeatID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesIDSeatsSeatID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesIDSeatsSeatID1Config = opts
	return api
}

// SetLicensesIDSeatsSeatID2Config sets method-level configuration for LicensesIDSeatsSeatID2.
// Options are applied to every future call to LicensesIDSeatsSeatID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesIDSeatsSeatID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesIDSeatsSeatID2Config = opts
	return api
}

// SetLicensesIDSeatsConfig sets method-level configuration for LicensesIDSeats.
// Options are applied to every future call to LicensesIDSeats and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesIDSeatsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesIDSeatsConfig = opts
	return api
}

// SetLicensesIDConfig sets method-level configuration for LicensesID.
// Options are applied to every future call to LicensesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesIDConfig = opts
	return api
}

// SetLicensesID1Config sets method-level configuration for LicensesID1.
// Options are applied to every future call to LicensesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesID1Config = opts
	return api
}

// SetLicensesID2Config sets method-level configuration for LicensesID2.
// Options are applied to every future call to LicensesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesID2Config = opts
	return api
}

// SetLicensesID3Config sets method-level configuration for LicensesID3.
// Options are applied to every future call to LicensesID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesID3Config = opts
	return api
}

// SetLicensesConfig sets method-level configuration for Licenses.
// Options are applied to every future call to Licenses and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicensesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licensesConfig = opts
	return api
}

// SetLicenses1Config sets method-level configuration for Licenses1.
// Options are applied to every future call to Licenses1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetLicenses1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.licenses1Config = opts
	return api
}

// SetCategoriesIDConfig sets method-level configuration for CategoriesID.
// Options are applied to every future call to CategoriesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategoriesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categoriesIDConfig = opts
	return api
}

// SetCategoriesID1Config sets method-level configuration for CategoriesID1.
// Options are applied to every future call to CategoriesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategoriesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categoriesID1Config = opts
	return api
}

// SetCategoriesID2Config sets method-level configuration for CategoriesID2.
// Options are applied to every future call to CategoriesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategoriesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categoriesID2Config = opts
	return api
}

// SetCategoriesID3Config sets method-level configuration for CategoriesID3.
// Options are applied to every future call to CategoriesID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategoriesID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categoriesID3Config = opts
	return api
}

// SetCategoriesConfig sets method-level configuration for Categories.
// Options are applied to every future call to Categories and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategoriesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categoriesConfig = opts
	return api
}

// SetCategories1Config sets method-level configuration for Categories1.
// Options are applied to every future call to Categories1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetCategories1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.categories1Config = opts
	return api
}

// SetManufacturersIDConfig sets method-level configuration for ManufacturersID.
// Options are applied to every future call to ManufacturersID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturersIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturersIDConfig = opts
	return api
}

// SetManufacturersID1Config sets method-level configuration for ManufacturersID1.
// Options are applied to every future call to ManufacturersID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturersID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturersID1Config = opts
	return api
}

// SetManufacturersID2Config sets method-level configuration for ManufacturersID2.
// Options are applied to every future call to ManufacturersID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturersID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturersID2Config = opts
	return api
}

// SetManufacturersID3Config sets method-level configuration for ManufacturersID3.
// Options are applied to every future call to ManufacturersID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturersID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturersID3Config = opts
	return api
}

// SetManufacturersConfig sets method-level configuration for Manufacturers.
// Options are applied to every future call to Manufacturers and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturersConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturersConfig = opts
	return api
}

// SetManufacturers1Config sets method-level configuration for Manufacturers1.
// Options are applied to every future call to Manufacturers1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetManufacturers1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.manufacturers1Config = opts
	return api
}

// SetSuppliersIDConfig sets method-level configuration for SuppliersID.
// Options are applied to every future call to SuppliersID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetSuppliersIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.suppliersIDConfig = opts
	return api
}

// SetSuppliersConfig sets method-level configuration for Suppliers.
// Options are applied to every future call to Suppliers and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetSuppliersConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.suppliersConfig = opts
	return api
}

// SetMaintenancesIDConfig sets method-level configuration for MaintenancesID.
// Options are applied to every future call to MaintenancesID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetMaintenancesIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.maintenancesIDConfig = opts
	return api
}

// SetMaintenancesID1Config sets method-level configuration for MaintenancesID1.
// Options are applied to every future call to MaintenancesID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetMaintenancesID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.maintenancesID1Config = opts
	return api
}

// SetMaintenancesID2Config sets method-level configuration for MaintenancesID2.
// Options are applied to every future call to MaintenancesID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetMaintenancesID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.maintenancesID2Config = opts
	return api
}

// SetMaintenancesConfig sets method-level configuration for Maintenances.
// Options are applied to every future call to Maintenances and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetMaintenancesConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.maintenancesConfig = opts
	return api
}

// SetMaintenances1Config sets method-level configuration for Maintenances1.
// Options are applied to every future call to Maintenances1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetMaintenances1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.maintenances1Config = opts
	return api
}

// SetDepartmentsIDConfig sets method-level configuration for DepartmentsID.
// Options are applied to every future call to DepartmentsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartmentsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departmentsIDConfig = opts
	return api
}

// SetDepartmentsID1Config sets method-level configuration for DepartmentsID1.
// Options are applied to every future call to DepartmentsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartmentsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departmentsID1Config = opts
	return api
}

// SetDepartmentsID2Config sets method-level configuration for DepartmentsID2.
// Options are applied to every future call to DepartmentsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartmentsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departmentsID2Config = opts
	return api
}

// SetDepartmentsID3Config sets method-level configuration for DepartmentsID3.
// Options are applied to every future call to DepartmentsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartmentsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departmentsID3Config = opts
	return api
}

// SetDepartmentsConfig sets method-level configuration for Departments.
// Options are applied to every future call to Departments and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartmentsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departmentsConfig = opts
	return api
}

// SetDepartments1Config sets method-level configuration for Departments1.
// Options are applied to every future call to Departments1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetDepartments1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.departments1Config = opts
	return api
}

// SetGroupsIDConfig sets method-level configuration for GroupsID.
// Options are applied to every future call to GroupsID and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroupsIDConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groupsIDConfig = opts
	return api
}

// SetGroupsID1Config sets method-level configuration for GroupsID1.
// Options are applied to every future call to GroupsID1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroupsID1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groupsID1Config = opts
	return api
}

// SetGroupsID2Config sets method-level configuration for GroupsID2.
// Options are applied to every future call to GroupsID2 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroupsID2Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groupsID2Config = opts
	return api
}

// SetGroupsID3Config sets method-level configuration for GroupsID3.
// Options are applied to every future call to GroupsID3 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroupsID3Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groupsID3Config = opts
	return api
}

// SetGroupsConfig sets method-level configuration for Groups.
// Options are applied to every future call to Groups and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroupsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groupsConfig = opts
	return api
}

// SetGroups1Config sets method-level configuration for Groups1.
// Options are applied to every future call to Groups1 and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetGroups1Config(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.groups1Config = opts
	return api
}

// SetSettingsBackupsDownloadFileConfig sets method-level configuration for SettingsBackupsDownloadFile.
// Options are applied to every future call to SettingsBackupsDownloadFile and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetSettingsBackupsDownloadFileConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.settingsBackupsDownloadFileConfig = opts
	return api
}

// SetSettingsBackupsConfig sets method-level configuration for SettingsBackups.
// Options are applied to every future call to SettingsBackups and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetSettingsBackupsConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.settingsBackupsConfig = opts
	return api
}

// SetReportsActivityConfig sets method-level configuration for ReportsActivity.
// Options are applied to every future call to ReportsActivity and take
// precedence over service-level config. Per-call options still take highest precedence.
func (api *Service) SetReportsActivityConfig(opts ...snipeitrestapisdkconfig.RequestOption) *Service {
	api.reportsActivityConfig = opts
	return api
}

// Checkout an asset to a user, location or another asset
func (api *Service) HardwareIDCheckout(ctx context.Context, id string, hardwareIDCheckoutRequest HardwareIDCheckoutRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDCheckoutConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/{id}/checkout").
		WithConfig(config).
		WithBody(hardwareIDCheckoutRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeText).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Checkin an asset
func (api *Service) HardwareIDCheckin(ctx context.Context, id string, hardwareIDCheckinRequest HardwareIDCheckinRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDCheckinConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/{id}/checkin").
		WithConfig(config).
		WithBody(hardwareIDCheckinRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeText).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the licenses checked out to an asset
func (api *Service) HardwareIDLicenses(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDLicensesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/{id}/licenses").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) HardwareIDFilesFileID(ctx context.Context, id string, fileID string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDFilesFileIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/hardware/{id}/files/{file_id}/delete").
		WithConfig(config).
		AddPathParam("id", id).
		AddPathParam("file_id", fileID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Download a hardware file
func (api *Service) HardwareIDFilesFileID1(ctx context.Context, id string, fileID string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDFilesFileID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/{id}/files/{file_id}").
		WithConfig(config).
		AddPathParam("id", id).
		AddPathParam("file_id", fileID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List uploaded files for an asset
func (api *Service) HardwareIDFiles(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDFilesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/{id}/files").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// To upload multiple files to an asset, send `file` as an array, such as `file[]`. See below for details.
func (api *Service) HardwareIDFiles1(ctx context.Context, id string, hardwareIDFilesRequest HardwareIDFilesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDFiles1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/{id}/files").
		WithConfig(config).
		WithBody(hardwareIDFilesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) PostAuditID(ctx context.Context, id string, params PostAuditIDRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.postAuditIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/{id}/audit").
		WithConfig(config).
		AddPathParam("id", id).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details of a specific asset
func (api *Service) HardwareID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a specific asset
func (api *Service) HardwareID1(ctx context.Context, id string, snipeItRestAPISDKHardwareIDRequest1 SnipeItRestAPISDKHardwareIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/hardware/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKHardwareIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Partially updates a specific asset
func (api *Service) HardwareID2(ctx context.Context, id string, snipeItRestAPISDKHardwareIDRequest2 SnipeItRestAPISDKHardwareIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/hardware/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKHardwareIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeText).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Deletes a specific asset
func (api *Service) HardwareID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/hardware/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeText).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details of a specific asset by asset tag
func (api *Service) HardwareBytagAssetTag(ctx context.Context, assetTag string, params HardwareBytagAssetTagRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareBytagAssetTagConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/bytag/{asset_tag}").
		WithConfig(config).
		AddPathParam("asset_tag", assetTag).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details of a specific asset by asset tag
func (api *Service) HardwareByserialSerial(ctx context.Context, serial string, params HardwareByserialSerialRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareByserialSerialConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/byserial/{serial}").
		WithConfig(config).
		AddPathParam("serial", serial).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve a list of assets that are due for auditing soon.
func (api *Service) HardwareAuditDue(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareAuditDueConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/audit/due").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve a list of assets that are overdue for auditing.
func (api *Service) HardwareAuditOverdue(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareAuditOverdueConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware/audit/overdue").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Mark an asset as audited
func (api *Service) HardwareAudit(ctx context.Context, hardwareAuditRequest HardwareAuditRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareAuditConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/audit").
		WithConfig(config).
		WithBody(hardwareAuditRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Restore a deleted asset
func (api *Service) HardwareIDRestore(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareIDRestoreConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware/{id}/restore").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of assets
func (api *Service) Hardware(ctx context.Context, params HardwareRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardwareConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/hardware").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Creates a new asset
func (api *Service) Hardware1(ctx context.Context, hardwareRequest HardwareRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.hardware1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/hardware").
		WithConfig(config).
		WithBody(hardwareRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Associate a custom field with a custom fieldset
func (api *Service) FieldsIDAssociate(ctx context.Context, id string, fieldsIDAssociateRequest FieldsIDAssociateRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsIDAssociateConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/fields/{id}/associate").
		WithConfig(config).
		WithBody(fieldsIDAssociateRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Removed the association of a custom field with a fieldset
func (api *Service) FieldsIDDisassociate(ctx context.Context, id string, fieldsIDDisassociateRequest FieldsIDDisassociateRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsIDDisassociateConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/fields/{id}/disassociate").
		WithConfig(config).
		WithBody(fieldsIDDisassociateRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return field info by id
func (api *Service) FieldsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/fields/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a custom field
func (api *Service) FieldsID1(ctx context.Context, id string, snipeItRestAPISDKFieldsIDRequest1 SnipeItRestAPISDKFieldsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/fields/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKFieldsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a custom field
func (api *Service) FieldsID2(ctx context.Context, id string, snipeItRestAPISDKFieldsIDRequest2 SnipeItRestAPISDKFieldsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/fields/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKFieldsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a custom field
func (api *Service) FieldsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/fields/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Returns a listing of available custom fields
func (api *Service) Fields(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/fields").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a custom field
func (api *Service) Fields1(ctx context.Context, fieldsRequest FieldsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fields1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/fields").
		WithConfig(config).
		WithBody(fieldsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return list of associated fields within a fieldset
func (api *Service) FieldsetsIDFields(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsetsIDFieldsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/fieldsets/{id}/fields").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return fieldset info by id
func (api *Service) FieldsetsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsetsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/fieldsets/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a Fieldset
func (api *Service) FieldsetsID1(ctx context.Context, id string, fieldsetsIDRequest FieldsetsIDRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsetsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/fieldsets/{id}").
		WithConfig(config).
		WithBody(fieldsetsIDRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a Fieldset
func (api *Service) FieldsetsID2(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsetsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/fieldsets/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List all custom fieldsets
func (api *Service) Fieldsets(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsetsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/fieldsets").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a Fieldset
func (api *Service) Fieldsets1(ctx context.Context, fieldsetsRequest FieldsetsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.fieldsets1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/fieldsets").
		WithConfig(config).
		WithBody(fieldsetsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve the specific details of a company by id
func (api *Service) CompaniesID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companiesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/companies/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a company's details
func (api *Service) CompaniesID1(ctx context.Context, id string, snipeItRestAPISDKCompaniesIDRequest1 SnipeItRestAPISDKCompaniesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companiesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/companies/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKCompaniesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a part of a company's details
func (api *Service) CompaniesID2(ctx context.Context, id string, snipeItRestAPISDKCompaniesIDRequest2 SnipeItRestAPISDKCompaniesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companiesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/companies/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKCompaniesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete's a company
func (api *Service) CompaniesID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companiesID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/companies/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of companies
func (api *Service) Companies(ctx context.Context, params CompaniesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companiesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/companies").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new company
func (api *Service) Companies1(ctx context.Context, companiesRequest CompaniesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.companies1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/companies").
		WithConfig(config).
		WithBody(companiesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get location details by id
func (api *Service) LocationsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locationsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/locations/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a location
func (api *Service) LocationsID1(ctx context.Context, id string, snipeItRestAPISDKLocationsIDRequest1 SnipeItRestAPISDKLocationsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locationsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/locations/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLocationsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Partially updates a location
func (api *Service) LocationsID2(ctx context.Context, id string, snipeItRestAPISDKLocationsIDRequest2 SnipeItRestAPISDKLocationsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locationsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/locations/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLocationsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Deletes a location
func (api *Service) LocationsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locationsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/locations/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List locations
func (api *Service) Locations(ctx context.Context, params LocationsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locationsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/locations").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new location
func (api *Service) Locations1(ctx context.Context, locationsRequest LocationsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.locations1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/locations").
		WithConfig(config).
		WithBody(locationsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Show which users a specific accessory has been checked out to
func (api *Service) AccessoriesIDCheckedout(ctx context.Context, id string, params AccessoriesIDCheckedoutRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesIDCheckedoutConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/accessories/{id}/checkedout").
		WithConfig(config).
		AddPathParam("id", id).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Checkin an accessory from a user
func (api *Service) AccessoriesIDCheckin(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesIDCheckinConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/accessories/{id}/checkin").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Check an accessory out to a user
func (api *Service) AccessoriesIDCheckout(ctx context.Context, id string, accessoriesIDCheckoutRequest AccessoriesIDCheckoutRequest, params AccessoriesIDCheckoutRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesIDCheckoutConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/accessories/{id}/checkout").
		WithConfig(config).
		WithBody(accessoriesIDCheckoutRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details on an accessory
func (api *Service) AccessoriesID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/accessories/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates an accessory
func (api *Service) AccessoriesID1(ctx context.Context, id string, snipeItRestAPISDKAccessoriesIDRequest1 SnipeItRestAPISDKAccessoriesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/accessories/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKAccessoriesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Selectively updates an accessory
func (api *Service) AccessoriesID2(ctx context.Context, id string, snipeItRestAPISDKAccessoriesIDRequest2 SnipeItRestAPISDKAccessoriesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/accessories/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKAccessoriesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Deletes an accessory
func (api *Service) AccessoriesID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/accessories/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of accessories
func (api *Service) Accessories(ctx context.Context, params AccessoriesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessoriesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/accessories").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new accessory
func (api *Service) Accessories1(ctx context.Context, accessoriesRequest AccessoriesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.accessories1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/accessories").
		WithConfig(config).
		WithBody(accessoriesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Check an consumable out to a user
func (api *Service) ConsumablesIDCheckout(ctx context.Context, id string, consumablesIDCheckoutRequest ConsumablesIDCheckoutRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesIDCheckoutConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/consumables/{id}/checkout").
		WithConfig(config).
		WithBody(consumablesIDCheckoutRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) ConsumableUsers(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumableUsersConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/consumables/{id}/users").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) GetNewEndpoint(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.getNewEndpointConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/consumables/{id}/user").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details on a consumable
func (api *Service) ConsumablesID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/consumables/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a consumable
func (api *Service) ConsumablesID1(ctx context.Context, id string, snipeItRestAPISDKConsumablesIDRequest1 SnipeItRestAPISDKConsumablesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/consumables/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKConsumablesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a portion of a consumable record
func (api *Service) ConsumablesID2(ctx context.Context, id string, snipeItRestAPISDKConsumablesIDRequest2 SnipeItRestAPISDKConsumablesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/consumables/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKConsumablesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Deletes a consumable
func (api *Service) ConsumablesID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/consumables/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of consumables
func (api *Service) Consumables(ctx context.Context, params ConsumablesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumablesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/consumables").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new consumable
func (api *Service) Consumables1(ctx context.Context, consumablesRequest ConsumablesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.consumables1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/consumables").
		WithConfig(config).
		WithBody(consumablesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Returns a list of which assets a component has been checked out to
func (api *Service) ComponentsIDAssets(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsIDAssetsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/components/{id}/assets").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Check an accessory out to an asset
func (api *Service) ComponentsIDCheckout(ctx context.Context, id string, componentsIDCheckoutRequest ComponentsIDCheckoutRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsIDCheckoutConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/components/{id}/checkout").
		WithConfig(config).
		WithBody(componentsIDCheckoutRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Check a component back in from an asset
func (api *Service) ComponentsIDCheckin(ctx context.Context, id string, componentsIDCheckinRequest ComponentsIDCheckinRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsIDCheckinConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/components/{id}/checkin").
		WithConfig(config).
		WithBody(componentsIDCheckinRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get the details on a component
func (api *Service) ComponentsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/components/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a component
func (api *Service) ComponentsID1(ctx context.Context, id string, snipeItRestAPISDKComponentsIDRequest1 SnipeItRestAPISDKComponentsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/components/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKComponentsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a some details of a component
func (api *Service) ComponentsID2(ctx context.Context, id string, snipeItRestAPISDKComponentsIDRequest2 SnipeItRestAPISDKComponentsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/components/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKComponentsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Deletes a component
func (api *Service) ComponentsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/components/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of components
func (api *Service) Components(ctx context.Context, params ComponentsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.componentsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/components").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Creates a component
func (api *Service) Components1(ctx context.Context, componentsRequest ComponentsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.components1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/components").
		WithConfig(config).
		WithBody(componentsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Restore a soft-deleted user
func (api *Service) UsersIDRestore(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDRestoreConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/users/{id}/restore").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get a list of assets checked out to the user
func (api *Service) UsersIDAssets(ctx context.Context, id string, params UsersIDAssetsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDAssetsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/{id}/assets").
		WithConfig(config).
		AddPathParam("id", id).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get a list of accessories checked out to the user
func (api *Service) UsersIDAccessories(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDAccessoriesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/{id}/accessories").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get a list of licenses checked out to the user
func (api *Service) UsersIDLicenses(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDLicensesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/{id}/licenses").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Show the accepted EULAs by a specific user
func (api *Service) UsersIDEulas(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDEulasConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/{id}/eulas").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// View user details
func (api *Service) UsersID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Partially update a user, passing only the fields you want to modify
func (api *Service) UsersID1(ctx context.Context, id string, snipeItRestAPISDKUsersIDRequest1 SnipeItRestAPISDKUsersIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/users/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKUsersIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a user
func (api *Service) UsersID2(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/users/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a user
func (api *Service) UsersID3(ctx context.Context, id string, snipeItRestAPISDKUsersIDRequest2 SnipeItRestAPISDKUsersIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/users/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKUsersIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get details on the current user accessing the API
func (api *Service) UsersMe(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersMeConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users/me").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List users
func (api *Service) Users(ctx context.Context, params UsersRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.usersConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/users").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new user
func (api *Service) Users1(ctx context.Context, usersRequest UsersRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.users1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/users").
		WithConfig(config).
		WithBody(usersRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// View assets with a specific status label
func (api *Service) StatuslabelsIDAssetlist(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsIDAssetlistConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/statuslabels/{id}/assetlist").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// View a status label
func (api *Service) StatuslabelsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/statuslabels/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates a status label
func (api *Service) StatuslabelsID1(ctx context.Context, id string, snipeItRestAPISDKStatuslabelsIDRequest1 SnipeItRestAPISDKStatuslabelsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/statuslabels/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKStatuslabelsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Updates selected fields in a status label
func (api *Service) StatuslabelsID2(ctx context.Context, id string, snipeItRestAPISDKStatuslabelsIDRequest2 SnipeItRestAPISDKStatuslabelsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/statuslabels/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKStatuslabelsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a status label
func (api *Service) StatuslabelsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/statuslabels/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve a list of status labels
func (api *Service) Statuslabels(ctx context.Context, params StatuslabelsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabelsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/statuslabels").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new status label
func (api *Service) Statuslabels1(ctx context.Context, statuslabelsRequest StatuslabelsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.statuslabels1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/statuslabels").
		WithConfig(config).
		WithBody(statuslabelsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) ModelsIDFilesFileID(ctx context.Context, id string, fileID string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsIDFilesFileIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/models/{id}/files/{file_id}").
		WithConfig(config).
		AddPathParam("id", id).
		AddPathParam("file_id", fileID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve a model's files by model ID
func (api *Service) ModelsIDFiles(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsIDFilesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/models/{id}/files").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Upload one or more files to a model
func (api *Service) ModelsIDFiles1(ctx context.Context, id string, modelsIDFilesRequest ModelsIDFilesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsIDFiles1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/models/{id}/files").
		WithConfig(config).
		WithBody(modelsIDFilesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Retrieve the specific details of a model by id
func (api *Service) ModelsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/models/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a model
func (api *Service) ModelsID1(ctx context.Context, id string, snipeItRestAPISDKModelsIDRequest1 SnipeItRestAPISDKModelsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/models/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKModelsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a model
func (api *Service) ModelsID2(ctx context.Context, id string, snipeItRestAPISDKModelsIDRequest2 SnipeItRestAPISDKModelsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/models/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKModelsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a model
func (api *Service) ModelsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/models/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Returns a list of models
func (api *Service) Models(ctx context.Context, params ModelsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.modelsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/models").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a model
func (api *Service) Models1(ctx context.Context, modelsRequest ModelsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.models1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/models").
		WithConfig(config).
		WithBody(modelsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Get details for one specific unique Seat ID for a particular license
func (api *Service) LicensesIDSeatsSeatID(ctx context.Context, id string, seatID string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesIDSeatsSeatIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/licenses/{id}/seats/{seat_id}").
		WithConfig(config).
		AddPathParam("id", id).
		AddPathParam("seat_id", seatID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update user or asset a license is checked-out to (Check-in/Check-out)
func (api *Service) LicensesIDSeatsSeatID1(ctx context.Context, id string, seatID string, snipeItRestAPISDKLicensesIDSeatsSeatIDRequest1 SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesIDSeatsSeatID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/licenses/{id}/seats/{seat_id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLicensesIDSeatsSeatIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		AddPathParam("seat_id", seatID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update user or asset a license is checked-out to (Check-in/Check-out)
func (api *Service) LicensesIDSeatsSeatID2(ctx context.Context, id string, seatID string, snipeItRestAPISDKLicensesIDSeatsSeatIDRequest2 SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesIDSeatsSeatID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/licenses/{id}/seats/{seat_id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLicensesIDSeatsSeatIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		AddPathParam("seat_id", seatID).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return all unique Seat ID's for a particular license
func (api *Service) LicensesIDSeats(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesIDSeatsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/licenses/{id}/seats").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) LicensesID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/licenses/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) LicensesID1(ctx context.Context, id string, snipeItRestAPISDKLicensesIDRequest1 SnipeItRestAPISDKLicensesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/licenses/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLicensesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) LicensesID2(ctx context.Context, id string, snipeItRestAPISDKLicensesIDRequest2 SnipeItRestAPISDKLicensesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/licenses/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKLicensesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) LicensesID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/licenses/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a listing of licenses
func (api *Service) Licenses(ctx context.Context, params LicensesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licensesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/licenses").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) Licenses1(ctx context.Context, licensesRequest LicensesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.licenses1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/licenses").
		WithConfig(config).
		WithBody(licensesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a Category by id
func (api *Service) CategoriesID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categoriesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/categories/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a Category
func (api *Service) CategoriesID1(ctx context.Context, id string, snipeItRestAPISDKCategoriesIDRequest1 SnipeItRestAPISDKCategoriesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categoriesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/categories/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKCategoriesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a Category
func (api *Service) CategoriesID2(ctx context.Context, id string, snipeItRestAPISDKCategoriesIDRequest2 SnipeItRestAPISDKCategoriesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categoriesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/categories/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKCategoriesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a Category
func (api *Service) CategoriesID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categoriesID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/categories/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List categories
func (api *Service) Categories(ctx context.Context, params CategoriesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categoriesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/categories").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a Category
func (api *Service) Categories1(ctx context.Context, categoriesRequest CategoriesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.categories1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/categories").
		WithConfig(config).
		WithBody(categoriesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// View a manufacturer
func (api *Service) ManufacturersID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturersIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/manufacturers/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update a Manufacturer
func (api *Service) ManufacturersID1(ctx context.Context, id string, snipeItRestAPISDKManufacturersIDRequest1 SnipeItRestAPISDKManufacturersIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturersID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/manufacturers/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKManufacturersIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Partially update a Manufacturer
func (api *Service) ManufacturersID2(ctx context.Context, id string, snipeItRestAPISDKManufacturersIDRequest2 SnipeItRestAPISDKManufacturersIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturersID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/manufacturers/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKManufacturersIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a manufacturer
func (api *Service) ManufacturersID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturersID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/manufacturers/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) Manufacturers(ctx context.Context, params ManufacturersRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturersConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/manufacturers").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a manufacturer
func (api *Service) Manufacturers1(ctx context.Context, manufacturersRequest ManufacturersRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.manufacturers1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/manufacturers").
		WithConfig(config).
		WithBody(manufacturersRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) SuppliersID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.suppliersIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/suppliers/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) Suppliers(ctx context.Context, params SuppliersRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.suppliersConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/suppliers").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update selected fields in an existing maintenance
func (api *Service) MaintenancesID(ctx context.Context, id string, snipeItRestAPISDKMaintenancesIDRequest1 SnipeItRestAPISDKMaintenancesIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.maintenancesIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/maintenances/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKMaintenancesIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Update selected fields in an existing maintenance
func (api *Service) MaintenancesID1(ctx context.Context, id string, snipeItRestAPISDKMaintenancesIDRequest2 SnipeItRestAPISDKMaintenancesIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.maintenancesID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/maintenances/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKMaintenancesIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a maintenance
func (api *Service) MaintenancesID2(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.maintenancesID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/maintenances/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List asset maintenances
func (api *Service) Maintenances(ctx context.Context, params MaintenancesRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.maintenancesConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/maintenances").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a new maintenance
func (api *Service) Maintenances1(ctx context.Context, maintenancesRequest MaintenancesRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.maintenances1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/maintenances").
		WithConfig(config).
		WithBody(maintenancesRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// View a department
func (api *Service) DepartmentsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departmentsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/departments/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Edit a department
func (api *Service) DepartmentsID1(ctx context.Context, id string, snipeItRestAPISDKDepartmentsIDRequest1 SnipeItRestAPISDKDepartmentsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departmentsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/departments/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKDepartmentsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Edit a department
func (api *Service) DepartmentsID2(ctx context.Context, id string, snipeItRestAPISDKDepartmentsIDRequest2 SnipeItRestAPISDKDepartmentsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departmentsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/departments/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKDepartmentsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a department
func (api *Service) DepartmentsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departmentsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/departments/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// List departments
func (api *Service) Departments(ctx context.Context, params DepartmentsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departmentsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/departments").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a department
func (api *Service) Departments1(ctx context.Context, departmentsRequest DepartmentsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.departments1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/departments").
		WithConfig(config).
		WithBody(departmentsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Return a group
func (api *Service) GroupsID(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groupsIDConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/groups/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Edit a group
func (api *Service) GroupsID1(ctx context.Context, id string, snipeItRestAPISDKGroupsIDRequest1 SnipeItRestAPISDKGroupsIDRequest1, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groupsID1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PUT").
		WithPath("/groups/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKGroupsIDRequest1).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Partially edit a group
func (api *Service) GroupsID2(ctx context.Context, id string, snipeItRestAPISDKGroupsIDRequest2 SnipeItRestAPISDKGroupsIDRequest2, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groupsID2Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("PATCH").
		WithPath("/groups/{id}").
		WithConfig(config).
		WithBody(snipeItRestAPISDKGroupsIDRequest2).
		AddHeader("CONTENT-TYPE", "application/json").
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Delete a group
func (api *Service) GroupsID3(ctx context.Context, id string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groupsID3Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("DELETE").
		WithPath("/groups/{id}").
		WithConfig(config).
		AddPathParam("id", id).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) Groups(ctx context.Context, params GroupsRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groupsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/groups").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

// Create a group
func (api *Service) Groups1(ctx context.Context, groupsRequest GroupsRequest, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.groups1Config {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("POST").
		WithPath("/groups").
		WithConfig(config).
		WithBody(groupsRequest).
		AddHeader("CONTENT-TYPE", "application/json").
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) SettingsBackupsDownloadFile(ctx context.Context, file string, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.settingsBackupsDownloadFileConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/settings/backups/download/{file}").
		WithConfig(config).
		AddPathParam("file", file).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) SettingsBackups(ctx context.Context, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.settingsBackupsConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/settings/backups").
		WithConfig(config).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}

func (api *Service) ReportsActivity(ctx context.Context, params ReportsActivityRequestParams, opts ...snipeitrestapisdkconfig.RequestOption) ([]byte, error) {
	config := *api.config()
	for _, opt := range api.reportsActivityConfig {
		opt(&config)
	}
	for _, opt := range opts {
		opt(&config)
	}

	httpRequest := httptransport.NewRequestBuilder().WithContext(ctx).
		WithMethod("GET").
		WithPath("/reports/activity").
		WithConfig(config).
		WithOptions(params).
		WithContentType(httptransport.ContentTypeJSON).
		WithResponseContentType(httptransport.ContentTypeJSON).
		WithSecuritySchemes([]httptransport.AuthScheme{httptransport.AuthSchemeBearer}).
		Build()

	httpClient := restClient.NewRestClient[[]byte, []byte](config, api.getHook())
	resp, err := httpClient.Call(*httpRequest)
	if err != nil {
		return nil, sharedmodels.NewSnipeItRestAPISDKError[[]byte](err)
	}

	return resp.Data, nil
}
