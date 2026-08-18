# SnipeItRestAPISDK1

A list of all methods in the `SnipeItRestAPISDK1` service. Click on the method name to view detailed information about that method.

| Methods                                                     | Description                                                                                             |
| :---------------------------------------------------------- | :------------------------------------------------------------------------------------------------------ |
| [HardwareIDCheckout](#hardwareidcheckout)                   | Checkout an asset to a user, location or another asset                                                  |
| [HardwareIDCheckin](#hardwareidcheckin)                     | Checkin an asset                                                                                        |
| [HardwareIDLicenses](#hardwareidlicenses)                   | Get the licenses checked out to an asset                                                                |
| [HardwareIDFilesFileID](#hardwareidfilesfileid)             |                                                                                                         |
| [HardwareIDFilesFileID1](#hardwareidfilesfileid1)           | Download a hardware file                                                                                |
| [HardwareIDFiles](#hardwareidfiles)                         | List uploaded files for an asset                                                                        |
| [HardwareIDFiles1](#hardwareidfiles1)                       | To upload multiple files to an asset, send `file` as an array, such as `file[]`. See below for details. |
| [PostAuditID](#postauditid)                                 |                                                                                                         |
| [HardwareID](#hardwareid)                                   | Get the details of a specific asset                                                                     |
| [HardwareID1](#hardwareid1)                                 | Updates a specific asset                                                                                |
| [HardwareID2](#hardwareid2)                                 | Partially updates a specific asset                                                                      |
| [HardwareID3](#hardwareid3)                                 | Deletes a specific asset                                                                                |
| [HardwareBytagAssetTag](#hardwarebytagassettag)             | Get the details of a specific asset by asset tag                                                        |
| [HardwareByserialSerial](#hardwarebyserialserial)           | Get the details of a specific asset by asset tag                                                        |
| [HardwareAuditDue](#hardwareauditdue)                       | Retrieve a list of assets that are due for auditing soon.                                               |
| [HardwareAuditOverdue](#hardwareauditoverdue)               | Retrieve a list of assets that are overdue for auditing.                                                |
| [HardwareAudit](#hardwareaudit)                             | Mark an asset as audited                                                                                |
| [HardwareIDRestore](#hardwareidrestore)                     | Restore a deleted asset                                                                                 |
| [Hardware](#hardware)                                       | Return a listing of assets                                                                              |
| [Hardware1](#hardware1)                                     | Creates a new asset                                                                                     |
| [FieldsIDAssociate](#fieldsidassociate)                     | Associate a custom field with a custom fieldset                                                         |
| [FieldsIDDisassociate](#fieldsiddisassociate)               | Removed the association of a custom field with a fieldset                                               |
| [FieldsID](#fieldsid)                                       | Return field info by id                                                                                 |
| [FieldsID1](#fieldsid1)                                     | Update a custom field                                                                                   |
| [FieldsID2](#fieldsid2)                                     | Update a custom field                                                                                   |
| [FieldsID3](#fieldsid3)                                     | Delete a custom field                                                                                   |
| [Fields](#fields)                                           | Returns a listing of available custom fields                                                            |
| [Fields1](#fields1)                                         | Create a custom field                                                                                   |
| [FieldsetsIDFields](#fieldsetsidfields)                     | Return list of associated fields within a fieldset                                                      |
| [FieldsetsID](#fieldsetsid)                                 | Return fieldset info by id                                                                              |
| [FieldsetsID1](#fieldsetsid1)                               | Update a Fieldset                                                                                       |
| [FieldsetsID2](#fieldsetsid2)                               | Delete a Fieldset                                                                                       |
| [Fieldsets](#fieldsets)                                     | List all custom fieldsets                                                                               |
| [Fieldsets1](#fieldsets1)                                   | Create a Fieldset                                                                                       |
| [CompaniesID](#companiesid)                                 | Retrieve the specific details of a company by id                                                        |
| [CompaniesID1](#companiesid1)                               | Updates a company's details                                                                             |
| [CompaniesID2](#companiesid2)                               | Updates a part of a company's details                                                                   |
| [CompaniesID3](#companiesid3)                               | Delete's a company                                                                                      |
| [Companies](#companies)                                     | Return a listing of companies                                                                           |
| [Companies1](#companies1)                                   | Create a new company                                                                                    |
| [LocationsID](#locationsid)                                 | Get location details by id                                                                              |
| [LocationsID1](#locationsid1)                               | Updates a location                                                                                      |
| [LocationsID2](#locationsid2)                               | Partially updates a location                                                                            |
| [LocationsID3](#locationsid3)                               | Deletes a location                                                                                      |
| [Locations](#locations)                                     | List locations                                                                                          |
| [Locations1](#locations1)                                   | Create a new location                                                                                   |
| [AccessoriesIDCheckedout](#accessoriesidcheckedout)         | Show which users a specific accessory has been checked out to                                           |
| [AccessoriesIDCheckin](#accessoriesidcheckin)               | Checkin an accessory from a user                                                                        |
| [AccessoriesIDCheckout](#accessoriesidcheckout)             | Check an accessory out to a user                                                                        |
| [AccessoriesID](#accessoriesid)                             | Get the details on an accessory                                                                         |
| [AccessoriesID1](#accessoriesid1)                           | Updates an accessory                                                                                    |
| [AccessoriesID2](#accessoriesid2)                           | Selectively updates an accessory                                                                        |
| [AccessoriesID3](#accessoriesid3)                           | Deletes an accessory                                                                                    |
| [Accessories](#accessories)                                 | Return a listing of accessories                                                                         |
| [Accessories1](#accessories1)                               | Create a new accessory                                                                                  |
| [ConsumablesIDCheckout](#consumablesidcheckout)             | Check an consumable out to a user                                                                       |
| [ConsumableUsers](#consumableusers)                         |                                                                                                         |
| [GetNewEndpoint](#getnewendpoint)                           |                                                                                                         |
| [ConsumablesID](#consumablesid)                             | Get the details on a consumable                                                                         |
| [ConsumablesID1](#consumablesid1)                           | Updates a consumable                                                                                    |
| [ConsumablesID2](#consumablesid2)                           | Updates a portion of a consumable record                                                                |
| [ConsumablesID3](#consumablesid3)                           | Deletes a consumable                                                                                    |
| [Consumables](#consumables)                                 | Return a listing of consumables                                                                         |
| [Consumables1](#consumables1)                               | Create a new consumable                                                                                 |
| [ComponentsIDAssets](#componentsidassets)                   | Returns a list of which assets a component has been checked out to                                      |
| [ComponentsIDCheckout](#componentsidcheckout)               | Check an accessory out to an asset                                                                      |
| [ComponentsIDCheckin](#componentsidcheckin)                 | Check a component back in from an asset                                                                 |
| [ComponentsID](#componentsid)                               | Get the details on a component                                                                          |
| [ComponentsID1](#componentsid1)                             | Updates a component                                                                                     |
| [ComponentsID2](#componentsid2)                             | Updates a some details of a component                                                                   |
| [ComponentsID3](#componentsid3)                             | Deletes a component                                                                                     |
| [Components](#components)                                   | Return a listing of components                                                                          |
| [Components1](#components1)                                 | Creates a component                                                                                     |
| [UsersIDRestore](#usersidrestore)                           | Restore a soft-deleted user                                                                             |
| [UsersIDAssets](#usersidassets)                             | Get a list of assets checked out to the user                                                            |
| [UsersIDAccessories](#usersidaccessories)                   | Get a list of accessories checked out to the user                                                       |
| [UsersIDLicenses](#usersidlicenses)                         | Get a list of licenses checked out to the user                                                          |
| [UsersIDEulas](#usersideulas)                               | Show the accepted EULAs by a specific user                                                              |
| [UsersID](#usersid)                                         | View user details                                                                                       |
| [UsersID1](#usersid1)                                       | Partially update a user, passing only the fields you want to modify                                     |
| [UsersID2](#usersid2)                                       | Delete a user                                                                                           |
| [UsersID3](#usersid3)                                       | Update a user                                                                                           |
| [UsersMe](#usersme)                                         | Get details on the current user accessing the API                                                       |
| [Users](#users)                                             | List users                                                                                              |
| [Users1](#users1)                                           | Create a new user                                                                                       |
| [StatuslabelsIDAssetlist](#statuslabelsidassetlist)         | View assets with a specific status label                                                                |
| [StatuslabelsID](#statuslabelsid)                           | View a status label                                                                                     |
| [StatuslabelsID1](#statuslabelsid1)                         | Updates a status label                                                                                  |
| [StatuslabelsID2](#statuslabelsid2)                         | Updates selected fields in a status label                                                               |
| [StatuslabelsID3](#statuslabelsid3)                         | Delete a status label                                                                                   |
| [Statuslabels](#statuslabels)                               | Retrieve a list of status labels                                                                        |
| [Statuslabels1](#statuslabels1)                             | Create a new status label                                                                               |
| [ModelsIDFilesFileID](#modelsidfilesfileid)                 |                                                                                                         |
| [ModelsIDFiles](#modelsidfiles)                             | Retrieve a model's files by model ID                                                                    |
| [ModelsIDFiles1](#modelsidfiles1)                           | Upload one or more files to a model                                                                     |
| [ModelsID](#modelsid)                                       | Retrieve the specific details of a model by id                                                          |
| [ModelsID1](#modelsid1)                                     | Update a model                                                                                          |
| [ModelsID2](#modelsid2)                                     | Update a model                                                                                          |
| [ModelsID3](#modelsid3)                                     | Delete a model                                                                                          |
| [Models](#models)                                           | Returns a list of models                                                                                |
| [Models1](#models1)                                         | Create a model                                                                                          |
| [LicensesIDSeatsSeatID](#licensesidseatsseatid)             | Get details for one specific unique Seat ID for a particular license                                    |
| [LicensesIDSeatsSeatID1](#licensesidseatsseatid1)           | Update user or asset a license is checked-out to (Check-in/Check-out)                                   |
| [LicensesIDSeatsSeatID2](#licensesidseatsseatid2)           | Update user or asset a license is checked-out to (Check-in/Check-out)                                   |
| [LicensesIDSeats](#licensesidseats)                         | Return all unique Seat ID's for a particular license                                                    |
| [LicensesID](#licensesid)                                   |                                                                                                         |
| [LicensesID1](#licensesid1)                                 |                                                                                                         |
| [LicensesID2](#licensesid2)                                 |                                                                                                         |
| [LicensesID3](#licensesid3)                                 |                                                                                                         |
| [Licenses](#licenses)                                       | Return a listing of licenses                                                                            |
| [Licenses1](#licenses1)                                     |                                                                                                         |
| [CategoriesID](#categoriesid)                               | Return a Category by id                                                                                 |
| [CategoriesID1](#categoriesid1)                             | Update a Category                                                                                       |
| [CategoriesID2](#categoriesid2)                             | Update a Category                                                                                       |
| [CategoriesID3](#categoriesid3)                             | Delete a Category                                                                                       |
| [Categories](#categories)                                   | List categories                                                                                         |
| [Categories1](#categories1)                                 | Create a Category                                                                                       |
| [ManufacturersID](#manufacturersid)                         | View a manufacturer                                                                                     |
| [ManufacturersID1](#manufacturersid1)                       | Update a Manufacturer                                                                                   |
| [ManufacturersID2](#manufacturersid2)                       | Partially update a Manufacturer                                                                         |
| [ManufacturersID3](#manufacturersid3)                       | Delete a manufacturer                                                                                   |
| [Manufacturers](#manufacturers)                             |                                                                                                         |
| [Manufacturers1](#manufacturers1)                           | Create a manufacturer                                                                                   |
| [SuppliersID](#suppliersid)                                 |                                                                                                         |
| [Suppliers](#suppliers)                                     |                                                                                                         |
| [MaintenancesID](#maintenancesid)                           | Update selected fields in an existing maintenance                                                       |
| [MaintenancesID1](#maintenancesid1)                         | Update selected fields in an existing maintenance                                                       |
| [MaintenancesID2](#maintenancesid2)                         | Delete a maintenance                                                                                    |
| [Maintenances](#maintenances)                               | List asset maintenances                                                                                 |
| [Maintenances1](#maintenances1)                             | Create a new maintenance                                                                                |
| [DepartmentsID](#departmentsid)                             | View a department                                                                                       |
| [DepartmentsID1](#departmentsid1)                           | Edit a department                                                                                       |
| [DepartmentsID2](#departmentsid2)                           | Edit a department                                                                                       |
| [DepartmentsID3](#departmentsid3)                           | Delete a department                                                                                     |
| [Departments](#departments)                                 | List departments                                                                                        |
| [Departments1](#departments1)                               | Create a department                                                                                     |
| [GroupsID](#groupsid)                                       | Return a group                                                                                          |
| [GroupsID1](#groupsid1)                                     | Edit a group                                                                                            |
| [GroupsID2](#groupsid2)                                     | Partially edit a group                                                                                  |
| [GroupsID3](#groupsid3)                                     | Delete a group                                                                                          |
| [Groups](#groups)                                           |                                                                                                         |
| [Groups1](#groups1)                                         | Create a group                                                                                          |
| [SettingsBackupsDownloadFile](#settingsbackupsdownloadfile) |                                                                                                         |
| [SettingsBackups](#settingsbackups)                         |                                                                                                         |
| [ReportsActivity](#reportsactivity)                         |                                                                                                         |

## HardwareIDCheckout

Checkout an asset to a user, location or another asset

- HTTP Method: `POST`
- Endpoint: `/hardware/{id}/checkout`

**Parameters**

| Name                      | Type                      | Required | Description                 |
| :------------------------ | :------------------------ | :------- | :-------------------------- |
| ctx                       | Context                   | ✅       | Default go language context |
| id                        | string                    | ✅       |                             |
| hardwareIDCheckoutRequest | HardwareIDCheckoutRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.HardwareIDCheckoutRequest{
  StatusID: snipeitrestapisdk.Nullable[float64](float64(696)),
  CheckoutToType: snipeitrestapisdk.Nullable[string]("user"),
  AssignedUser: snipeitrestapisdk.Nullable[float64](float64(9959)),
  AssignedAsset: snipeitrestapisdk.Nullable[float64](float64(760)),
  AssignedLocation: snipeitrestapisdk.Nullable[float64](float64(7745)),
  ExpectedCheckin: snipeitrestapisdk.Nullable[string]("1958-09-04"),
  CheckoutAt: snipeitrestapisdk.Nullable[string]("1967-09-16"),
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Note: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.HardwareIDCheckout(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDCheckin

Checkin an asset

- HTTP Method: `POST`
- Endpoint: `/hardware/{id}/checkin`

**Parameters**

| Name                     | Type                     | Required | Description                 |
| :----------------------- | :----------------------- | :------- | :-------------------------- |
| ctx                      | Context                  | ✅       | Default go language context |
| id                       | string                   | ✅       |                             |
| hardwareIDCheckinRequest | HardwareIDCheckinRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.HardwareIDCheckinRequest{
  StatusID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Name: snipeitrestapisdk.Nullable[string]("null"),
  Note: snipeitrestapisdk.Nullable[string]("string"),
  LocationID: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.HardwareIDCheckin(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDLicenses

Get the licenses checked out to an asset

- HTTP Method: `GET`
- Endpoint: `/hardware/{id}/licenses`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareIDLicenses(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDFilesFileID

- HTTP Method: `DELETE`
- Endpoint: `/hardware/{id}/files/{file_id}/delete`

**Parameters**

| Name   | Type    | Required | Description                 |
| :----- | :------ | :------- | :-------------------------- |
| ctx    | Context | ✅       | Default go language context |
| id     | string  | ✅       |                             |
| fileID | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareIDFilesFileID(context.Background(), "id", "file_id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDFilesFileID1

Download a hardware file

- HTTP Method: `GET`
- Endpoint: `/hardware/{id}/files/{file_id}`

**Parameters**

| Name   | Type    | Required | Description                 |
| :----- | :------ | :------- | :-------------------------- |
| ctx    | Context | ✅       | Default go language context |
| id     | string  | ✅       |                             |
| fileID | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareIDFilesFileID1(context.Background(), "id", "file_id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDFiles

List uploaded files for an asset

- HTTP Method: `GET`
- Endpoint: `/hardware/{id}/files`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareIDFiles(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDFiles1

To upload multiple files to an asset, send `file` as an array, such as `file[]`. See below for details.

- HTTP Method: `POST`
- Endpoint: `/hardware/{id}/files`

**Parameters**

| Name                   | Type                   | Required | Description                 |
| :--------------------- | :--------------------- | :------- | :-------------------------- |
| ctx                    | Context                | ✅       | Default go language context |
| id                     | string                 | ✅       |                             |
| hardwareIDFilesRequest | HardwareIDFilesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.HardwareIDFilesRequest{
  File: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.HardwareIDFiles1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## PostAuditID

- HTTP Method: `POST`
- Endpoint: `/hardware/{id}/audit`

**Parameters**

| Name   | Type                     | Required | Description                   |
| :----- | :----------------------- | :------- | :---------------------------- |
| ctx    | Context                  | ✅       | Default go language context   |
| id     | string                   | ✅       |                               |
| params | PostAuditIDRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.PostAuditIDRequestParams{
  LocationID: snipeitrestapisdk.Nullable[string]("location_id"),
  Note: snipeitrestapisdk.Nullable[string]("note"),
  UpdateLocation: snipeitrestapisdk.Nullable[string]("false"),
}

response, err := client.SnipeItRestAPISDK1.PostAuditID(context.Background(), "id", params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareID

Get the details of a specific asset

- HTTP Method: `GET`
- Endpoint: `/hardware/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareID1

Updates a specific asset

- HTTP Method: `PUT`
- Endpoint: `/hardware/{id}`

**Parameters**

| Name                                | Type                                | Required | Description                 |
| :---------------------------------- | :---------------------------------- | :------- | :-------------------------- |
| ctx                                 | Context                             | ✅       | Default go language context |
| id                                  | string                              | ✅       |                             |
| snipeItRestAPISDKHardwareIDRequest1 | SnipeItRestAPISDKHardwareIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKHardwareIDRequest1{
  AssetTag: snipeitrestapisdk.Nullable[string]("string"),
  StatusID: snipeitrestapisdk.Nullable[float64](float64(4818)),
  ModelID: snipeitrestapisdk.Nullable[float64](float64(6352)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  LastCheckout: snipeitrestapisdk.Nullable[string]("null"),
  AssignedUser: snipeitrestapisdk.Nullable[any]([]byte{}),
  AssignedLocation: snipeitrestapisdk.Nullable[any]([]byte{}),
  AssignedAsset: snipeitrestapisdk.Nullable[any]([]byte{}),
  CompanyID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Serial: snipeitrestapisdk.Nullable[string]("null"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  WarrantyMonths: snipeitrestapisdk.Nullable[any]([]byte{}),
  PurchaseCost: snipeitrestapisdk.Nullable[any]([]byte{}),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("null"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  Archived: snipeitrestapisdk.Nullable[bool](true),
  RtdLocationID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Name: snipeitrestapisdk.Nullable[string]("null"),
  LocationID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Image: snipeitrestapisdk.Nullable[string]("null"),
  Byod: snipeitrestapisdk.Nullable[float64](float64(1041)),
}

response, err := client.SnipeItRestAPISDK1.HardwareID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareID2

Partially updates a specific asset

- HTTP Method: `PATCH`
- Endpoint: `/hardware/{id}`

**Parameters**

| Name                                | Type                                | Required | Description                 |
| :---------------------------------- | :---------------------------------- | :------- | :-------------------------- |
| ctx                                 | Context                             | ✅       | Default go language context |
| id                                  | string                              | ✅       |                             |
| snipeItRestAPISDKHardwareIDRequest2 | SnipeItRestAPISDKHardwareIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKHardwareIDRequest2{
  AssetTag: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("null"),
  StatusID: snipeitrestapisdk.Nullable[float64](float64(9699)),
  ModelID: snipeitrestapisdk.Nullable[float64](float64(7972)),
  LastCheckout: snipeitrestapisdk.Nullable[string]("1986-04-13"),
  AssignedUser: snipeitrestapisdk.Nullable[any]([]byte{}),
  AssignedLocation: snipeitrestapisdk.Nullable[any]([]byte{}),
  AssignedAsset: snipeitrestapisdk.Nullable[any]([]byte{}),
  CompanyID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Serial: snipeitrestapisdk.Nullable[string]("null"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("null"),
  WarrantyMonths: snipeitrestapisdk.Nullable[any]([]byte{}),
  PurchaseCost: snipeitrestapisdk.Nullable[any]([]byte{}),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("null"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  Archived: snipeitrestapisdk.Nullable[bool](true),
  RtdLocationID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Name: snipeitrestapisdk.Nullable[string]("null"),
  LocationID: snipeitrestapisdk.Nullable[string]("null"),
  Byod: snipeitrestapisdk.Nullable[float64](float64(6362)),
}

response, err := client.SnipeItRestAPISDK1.HardwareID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareID3

Deletes a specific asset

- HTTP Method: `DELETE`
- Endpoint: `/hardware/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareBytagAssetTag

Get the details of a specific asset by asset tag

- HTTP Method: `GET`
- Endpoint: `/hardware/bytag/{asset_tag}`

**Parameters**

| Name     | Type                               | Required | Description                   |
| :------- | :--------------------------------- | :------- | :---------------------------- |
| ctx      | Context                            | ✅       | Default go language context   |
| assetTag | string                             | ✅       |                               |
| params   | HardwareBytagAssetTagRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.HardwareBytagAssetTagRequestParams{
  Deleted: snipeitrestapisdk.Nullable[string]("false"),
}

response, err := client.SnipeItRestAPISDK1.HardwareBytagAssetTag(context.Background(), "asset_tag", params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareByserialSerial

Get the details of a specific asset by asset tag

- HTTP Method: `GET`
- Endpoint: `/hardware/byserial/{serial}`

**Parameters**

| Name   | Type                                | Required | Description                   |
| :----- | :---------------------------------- | :------- | :---------------------------- |
| ctx    | Context                             | ✅       | Default go language context   |
| serial | string                              | ✅       |                               |
| params | HardwareByserialSerialRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.HardwareByserialSerialRequestParams{
  Deleted: snipeitrestapisdk.Nullable[string]("false"),
}

response, err := client.SnipeItRestAPISDK1.HardwareByserialSerial(context.Background(), "serial", params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareAuditDue

Retrieve a list of assets that are due for auditing soon.

- HTTP Method: `GET`
- Endpoint: `/hardware/audit/due`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareAuditDue(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareAuditOverdue

Retrieve a list of assets that are overdue for auditing.

- HTTP Method: `GET`
- Endpoint: `/hardware/audit/overdue`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareAuditOverdue(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareAudit

Mark an asset as audited

- HTTP Method: `POST`
- Endpoint: `/hardware/audit`

**Parameters**

| Name                 | Type                 | Required | Description                 |
| :------------------- | :------------------- | :------- | :-------------------------- |
| ctx                  | Context              | ✅       | Default go language context |
| hardwareAuditRequest | HardwareAuditRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.HardwareAuditRequest{
  AssetTag: snipeitrestapisdk.Nullable[string]("string"),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(3590)),
  NextAuditDate: snipeitrestapisdk.Nullable[string]("2001-07-30"),
}

response, err := client.SnipeItRestAPISDK1.HardwareAudit(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## HardwareIDRestore

Restore a deleted asset

- HTTP Method: `POST`
- Endpoint: `/hardware/{id}/restore`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.HardwareIDRestore(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Hardware

Return a listing of assets

- HTTP Method: `GET`
- Endpoint: `/hardware`

**Parameters**

| Name   | Type                  | Required | Description                   |
| :----- | :-------------------- | :------- | :---------------------------- |
| ctx    | Context               | ✅       | Default go language context   |
| params | HardwareRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.HardwareRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("2"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  ModelID: snipeitrestapisdk.Nullable[string]("697"),
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("697"),
  CompanyID: snipeitrestapisdk.Nullable[string]("697"),
  LocationID: snipeitrestapisdk.Nullable[string]("697"),
  Status: snipeitrestapisdk.Nullable[string]("string"),
  StatusID: snipeitrestapisdk.Nullable[string]("697"),
  AssignedTo: snipeitrestapisdk.Nullable[string]("4121"),
  AssignedType: snipeitrestapisdk.Nullable[string]("App\\Models\\User"),
  Filter: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Hardware(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Hardware1

Creates a new asset

- HTTP Method: `POST`
- Endpoint: `/hardware`

**Parameters**

| Name            | Type            | Required | Description                 |
| :-------------- | :-------------- | :------- | :-------------------------- |
| ctx             | Context         | ✅       | Default go language context |
| hardwareRequest | HardwareRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.HardwareRequest{
  AssetTag: snipeitrestapisdk.Nullable[string]("string"),
  StatusID: snipeitrestapisdk.Nullable[float64](float64(9986)),
  ModelID: snipeitrestapisdk.Nullable[float64](float64(6015)),
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Image: snipeitrestapisdk.Nullable[string]("string"),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1983-11-05"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(8421.76427147346)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Archived: snipeitrestapisdk.Nullable[bool](true),
  WarrantyMonths: snipeitrestapisdk.Nullable[any]([]byte{}),
  Depreciate: snipeitrestapisdk.Nullable[bool](true),
  SupplierID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  RtdLocationID: snipeitrestapisdk.Nullable[any]([]byte{}),
  LastAuditDate: snipeitrestapisdk.Nullable[string]("1948-09-19"),
  LocationID: snipeitrestapisdk.Nullable[any]([]byte{}),
  Byod: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.Hardware1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsIDAssociate

Associate a custom field with a custom fieldset

- HTTP Method: `POST`
- Endpoint: `/fields/{id}/associate`

**Parameters**

| Name                     | Type                     | Required | Description                 |
| :----------------------- | :----------------------- | :------- | :-------------------------- |
| ctx                      | Context                  | ✅       | Default go language context |
| id                       | string                   | ✅       |                             |
| fieldsIDAssociateRequest | FieldsIDAssociateRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.FieldsIDAssociateRequest{
  FieldsetID: snipeitrestapisdk.Nullable[float64](float64(2620)),
}

response, err := client.SnipeItRestAPISDK1.FieldsIDAssociate(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsIDDisassociate

Removed the association of a custom field with a fieldset

- HTTP Method: `POST`
- Endpoint: `/fields/{id}/disassociate`

**Parameters**

| Name                        | Type                        | Required | Description                 |
| :-------------------------- | :-------------------------- | :------- | :-------------------------- |
| ctx                         | Context                     | ✅       | Default go language context |
| id                          | string                      | ✅       |                             |
| fieldsIDDisassociateRequest | FieldsIDDisassociateRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.FieldsIDDisassociateRequest{
  FieldsetID: snipeitrestapisdk.Nullable[float64](float64(2620)),
}

response, err := client.SnipeItRestAPISDK1.FieldsIDDisassociate(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsID

Return field info by id

- HTTP Method: `GET`
- Endpoint: `/fields/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.FieldsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsID1

Update a custom field

- HTTP Method: `PUT`
- Endpoint: `/fields/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKFieldsIDRequest1 | SnipeItRestAPISDKFieldsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKFieldsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Element: snipeitrestapisdk.Nullable[string]("text"),
}

response, err := client.SnipeItRestAPISDK1.FieldsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsID2

Update a custom field

- HTTP Method: `PATCH`
- Endpoint: `/fields/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKFieldsIDRequest2 | SnipeItRestAPISDKFieldsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKFieldsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Element: snipeitrestapisdk.Nullable[string]("textarea"),
}

response, err := client.SnipeItRestAPISDK1.FieldsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsID3

Delete a custom field

- HTTP Method: `DELETE`
- Endpoint: `/fields/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.FieldsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Fields

Returns a listing of available custom fields

- HTTP Method: `GET`
- Endpoint: `/fields`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.Fields(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Fields1

Create a custom field

- HTTP Method: `POST`
- Endpoint: `/fields`

**Parameters**

| Name          | Type          | Required | Description                 |
| :------------ | :------------ | :------- | :-------------------------- |
| ctx           | Context       | ✅       | Default go language context |
| fieldsRequest | FieldsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.FieldsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Element: snipeitrestapisdk.Nullable[string]("text"),
  FieldValues: snipeitrestapisdk.Nullable[string]("string"),
  ShowInEmail: snipeitrestapisdk.Nullable[bool](true),
  Format: snipeitrestapisdk.Nullable[string]("string"),
  FieldEncrypted: snipeitrestapisdk.Nullable[bool](true),
  HelpText: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Fields1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsetsIDFields

Return list of associated fields within a fieldset

- HTTP Method: `GET`
- Endpoint: `/fieldsets/{id}/fields`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.FieldsetsIDFields(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsetsID

Return fieldset info by id

- HTTP Method: `GET`
- Endpoint: `/fieldsets/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.FieldsetsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsetsID1

Update a Fieldset

- HTTP Method: `PUT`
- Endpoint: `/fieldsets/{id}`

**Parameters**

| Name               | Type               | Required | Description                 |
| :----------------- | :----------------- | :------- | :-------------------------- |
| ctx                | Context            | ✅       | Default go language context |
| id                 | string             | ✅       |                             |
| fieldsetsIDRequest | FieldsetsIDRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.FieldsetsIDRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.FieldsetsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## FieldsetsID2

Delete a Fieldset

- HTTP Method: `DELETE`
- Endpoint: `/fieldsets/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.FieldsetsID2(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Fieldsets

List all custom fieldsets

- HTTP Method: `GET`
- Endpoint: `/fieldsets`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.Fieldsets(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Fieldsets1

Create a Fieldset

- HTTP Method: `POST`
- Endpoint: `/fieldsets`

**Parameters**

| Name             | Type             | Required | Description                 |
| :--------------- | :--------------- | :------- | :-------------------------- |
| ctx              | Context          | ✅       | Default go language context |
| fieldsetsRequest | FieldsetsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.FieldsetsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Fieldsets1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CompaniesID

Retrieve the specific details of a company by id

- HTTP Method: `GET`
- Endpoint: `/companies/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.CompaniesID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CompaniesID1

Updates a company's details

- HTTP Method: `PUT`
- Endpoint: `/companies/{id}`

**Parameters**

| Name                                 | Type                                 | Required | Description                 |
| :----------------------------------- | :----------------------------------- | :------- | :-------------------------- |
| ctx                                  | Context                              | ✅       | Default go language context |
| id                                   | string                               | ✅       |                             |
| snipeItRestAPISDKCompaniesIDRequest1 | SnipeItRestAPISDKCompaniesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKCompaniesIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.CompaniesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CompaniesID2

Updates a part of a company's details

- HTTP Method: `PATCH`
- Endpoint: `/companies/{id}`

**Parameters**

| Name                                 | Type                                 | Required | Description                 |
| :----------------------------------- | :----------------------------------- | :------- | :-------------------------- |
| ctx                                  | Context                              | ✅       | Default go language context |
| id                                   | string                               | ✅       |                             |
| snipeItRestAPISDKCompaniesIDRequest2 | SnipeItRestAPISDKCompaniesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKCompaniesIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.CompaniesID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CompaniesID3

Delete's a company

- HTTP Method: `DELETE`
- Endpoint: `/companies/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.CompaniesID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Companies

Return a listing of companies

- HTTP Method: `GET`
- Endpoint: `/companies`

**Parameters**

| Name   | Type                   | Required | Description                   |
| :----- | :--------------------- | :------- | :---------------------------- |
| ctx    | Context                | ✅       | Default go language context   |
| params | CompaniesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.CompaniesRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Companies(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Companies1

Create a new company

- HTTP Method: `POST`
- Endpoint: `/companies`

**Parameters**

| Name             | Type             | Required | Description                 |
| :--------------- | :--------------- | :------- | :-------------------------- |
| ctx              | Context          | ✅       | Default go language context |
| companiesRequest | CompaniesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.CompaniesRequest{
  Name: snipeitrestapisdk.Nullable[string]("Google, inc."),
}

response, err := client.SnipeItRestAPISDK1.Companies1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LocationsID

Get location details by id

- HTTP Method: `GET`
- Endpoint: `/locations/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LocationsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LocationsID1

Updates a location

- HTTP Method: `PUT`
- Endpoint: `/locations/{id}`

**Parameters**

| Name                                 | Type                                 | Required | Description                 |
| :----------------------------------- | :----------------------------------- | :------- | :-------------------------- |
| ctx                                  | Context                              | ✅       | Default go language context |
| id                                   | string                               | ✅       |                             |
| snipeItRestAPISDKLocationsIDRequest1 | SnipeItRestAPISDKLocationsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLocationsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Address: snipeitrestapisdk.Nullable[string]("string"),
  Address2: snipeitrestapisdk.Nullable[string]("string"),
  City: snipeitrestapisdk.Nullable[string]("string"),
  State: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  LdapOu: snipeitrestapisdk.Nullable[string]("string"),
  Currency: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(770)),
  ParentID: snipeitrestapisdk.Nullable[float64](float64(1187)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(7260)),
}

response, err := client.SnipeItRestAPISDK1.LocationsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LocationsID2

Partially updates a location

- HTTP Method: `PATCH`
- Endpoint: `/locations/{id}`

**Parameters**

| Name                                 | Type                                 | Required | Description                 |
| :----------------------------------- | :----------------------------------- | :------- | :-------------------------- |
| ctx                                  | Context                              | ✅       | Default go language context |
| id                                   | string                               | ✅       |                             |
| snipeItRestAPISDKLocationsIDRequest2 | SnipeItRestAPISDKLocationsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLocationsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Address: snipeitrestapisdk.Nullable[string]("string"),
  Address2: snipeitrestapisdk.Nullable[string]("string"),
  City: snipeitrestapisdk.Nullable[string]("string"),
  State: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  Currency: snipeitrestapisdk.Nullable[string]("string"),
  LdapOu: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(2386)),
  ParentID: snipeitrestapisdk.Nullable[float64](float64(5876)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(9831)),
}

response, err := client.SnipeItRestAPISDK1.LocationsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LocationsID3

Deletes a location

- HTTP Method: `DELETE`
- Endpoint: `/locations/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LocationsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Locations

List locations

- HTTP Method: `GET`
- Endpoint: `/locations`

**Parameters**

| Name   | Type                   | Required | Description                   |
| :----- | :--------------------- | :------- | :---------------------------- |
| ctx    | Context                | ✅       | Default go language context   |
| params | LocationsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.LocationsRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("string"),
  Address: snipeitrestapisdk.Nullable[string]("string"),
  Address2: snipeitrestapisdk.Nullable[string]("string"),
  City: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Locations(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Locations1

Create a new location

- HTTP Method: `POST`
- Endpoint: `/locations`

**Parameters**

| Name             | Type             | Required | Description                 |
| :--------------- | :--------------- | :------- | :-------------------------- |
| ctx              | Context          | ✅       | Default go language context |
| locationsRequest | LocationsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.LocationsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Address: snipeitrestapisdk.Nullable[string]("string"),
  Address2: snipeitrestapisdk.Nullable[string]("string"),
  City: snipeitrestapisdk.Nullable[string]("string"),
  State: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  LdapOu: snipeitrestapisdk.Nullable[string]("string"),
  ParentID: snipeitrestapisdk.Nullable[float64](float64(9278)),
  Currency: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(1923)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(7054)),
}

response, err := client.SnipeItRestAPISDK1.Locations1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesIDCheckedout

Show which users a specific accessory has been checked out to

- HTTP Method: `GET`
- Endpoint: `/accessories/{id}/checkedout`

**Parameters**

| Name   | Type                                 | Required | Description                   |
| :----- | :----------------------------------- | :------- | :---------------------------- |
| ctx    | Context                              | ✅       | Default go language context   |
| id     | string                               | ✅       |                               |
| params | AccessoriesIDCheckedoutRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.AccessoriesIDCheckedoutRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("697"),
  Offset: snipeitrestapisdk.Nullable[string]("697"),
}

response, err := client.SnipeItRestAPISDK1.AccessoriesIDCheckedout(context.Background(), "id", params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesIDCheckin

Checkin an accessory from a user

- HTTP Method: `POST`
- Endpoint: `/accessories/{id}/checkin`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.AccessoriesIDCheckin(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesIDCheckout

Check an accessory out to a user

- HTTP Method: `POST`
- Endpoint: `/accessories/{id}/checkout`

**Parameters**

| Name                         | Type                               | Required | Description                   |
| :--------------------------- | :--------------------------------- | :------- | :---------------------------- |
| ctx                          | Context                            | ✅       | Default go language context   |
| id                           | string                             | ✅       |                               |
| accessoriesIDCheckoutRequest | AccessoriesIDCheckoutRequest       | ✅       |                               |
| params                       | AccessoriesIDCheckoutRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.AccessoriesIDCheckoutRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("697"),
  Offset: snipeitrestapisdk.Nullable[string]("string"),
}


request := snipeitrestapisdk1.AccessoriesIDCheckoutRequest{
  AssignedUser: snipeitrestapisdk.Nullable[float64](float64(8944)),
  Note: snipeitrestapisdk.Nullable[string]("string"),
  CheckoutQty: snipeitrestapisdk.Nullable[float64](float64(1)),
}

response, err := client.SnipeItRestAPISDK1.AccessoriesIDCheckout(context.Background(), "id", request, params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesID

Get the details on an accessory

- HTTP Method: `GET`
- Endpoint: `/accessories/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.AccessoriesID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesID1

Updates an accessory

- HTTP Method: `PUT`
- Endpoint: `/accessories/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKAccessoriesIDRequest1 | SnipeItRestAPISDKAccessoriesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKAccessoriesIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(108)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(3111)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(8758.814348283473)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(3946)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(5560)),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(1362)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(4925)),
}

response, err := client.SnipeItRestAPISDK1.AccessoriesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesID2

Selectively updates an accessory

- HTTP Method: `PATCH`
- Endpoint: `/accessories/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKAccessoriesIDRequest2 | SnipeItRestAPISDKAccessoriesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKAccessoriesIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(1273)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(5939.734669536836)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(1920)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(1337)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(5436)),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(9823)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(5836)),
}

response, err := client.SnipeItRestAPISDK1.AccessoriesID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## AccessoriesID3

Deletes an accessory

- HTTP Method: `DELETE`
- Endpoint: `/accessories/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.AccessoriesID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Accessories

Return a listing of accessories

- HTTP Method: `GET`
- Endpoint: `/accessories`

**Parameters**

| Name   | Type                     | Required | Description                   |
| :----- | :----------------------- | :------- | :---------------------------- |
| ctx    | Context                  | ✅       | Default go language context   |
| params | AccessoriesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.AccessoriesRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("null"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  Expand: snipeitrestapisdk.Nullable[string]("false"),
}

response, err := client.SnipeItRestAPISDK1.Accessories(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Accessories1

Create a new accessory

- HTTP Method: `POST`
- Endpoint: `/accessories`

**Parameters**

| Name               | Type               | Required | Description                 |
| :----------------- | :----------------- | :------- | :-------------------------- |
| ctx                | Context            | ✅       | Default go language context |
| accessoriesRequest | AccessoriesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.AccessoriesRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(5832)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(6133)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(1864.8675093295087)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(4096)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(8925)),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(2080)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(6308)),
}

response, err := client.SnipeItRestAPISDK1.Accessories1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumablesIDCheckout

Check an consumable out to a user

- HTTP Method: `POST`
- Endpoint: `/consumables/{id}/checkout`

**Parameters**

| Name                         | Type                         | Required | Description                 |
| :--------------------------- | :--------------------------- | :------- | :-------------------------- |
| ctx                          | Context                      | ✅       | Default go language context |
| id                           | string                       | ✅       |                             |
| consumablesIDCheckoutRequest | ConsumablesIDCheckoutRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ConsumablesIDCheckoutRequest{
  AssignedTo: snipeitrestapisdk.Nullable[float64](float64(9206)),
  CheckoutQty: snipeitrestapisdk.Nullable[float64](float64(7694)),
}

response, err := client.SnipeItRestAPISDK1.ConsumablesIDCheckout(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumableUsers

- HTTP Method: `GET`
- Endpoint: `/consumables/{id}/users`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ConsumableUsers(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## GetNewEndpoint

- HTTP Method: `GET`
- Endpoint: `/consumables/{id}/user`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.GetNewEndpoint(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumablesID

Get the details on a consumable

- HTTP Method: `GET`
- Endpoint: `/consumables/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ConsumablesID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumablesID1

Updates a consumable

- HTTP Method: `PUT`
- Endpoint: `/consumables/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKConsumablesIDRequest1 | SnipeItRestAPISDKConsumablesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKConsumablesIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(9750)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(541)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(952)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("string"),
  LocationID: snipeitrestapisdk.Nullable[string]("string"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1966-09-16"),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(6704)),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  ItemNo: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ConsumablesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumablesID2

Updates a portion of a consumable record

- HTTP Method: `PATCH`
- Endpoint: `/consumables/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKConsumablesIDRequest2 | SnipeItRestAPISDKConsumablesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKConsumablesIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(9750)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(541)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(952)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("string"),
  LocationID: snipeitrestapisdk.Nullable[string]("string"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1966-09-16"),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(6704)),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  ItemNo: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ConsumablesID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ConsumablesID3

Deletes a consumable

- HTTP Method: `DELETE`
- Endpoint: `/consumables/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ConsumablesID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Consumables

Return a listing of consumables

- HTTP Method: `GET`
- Endpoint: `/consumables`

**Parameters**

| Name   | Type                     | Required | Description                   |
| :----- | :----------------------- | :------- | :---------------------------- |
| ctx    | Context                  | ✅       | Default go language context   |
| params | ConsumablesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.ConsumablesRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("order_number"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  Expand: snipeitrestapisdk.Nullable[string]("false"),
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  CompanyID: snipeitrestapisdk.Nullable[string]("697"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("697"),
}

response, err := client.SnipeItRestAPISDK1.Consumables(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Consumables1

Create a new consumable

- HTTP Method: `POST`
- Endpoint: `/consumables`

**Parameters**

| Name               | Type               | Required | Description                 |
| :----------------- | :----------------- | :------- | :-------------------------- |
| ctx                | Context            | ✅       | Default go language context |
| consumablesRequest | ConsumablesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ConsumablesRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(9750)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(541)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(952)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("string"),
  LocationID: snipeitrestapisdk.Nullable[string]("string"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1966-09-16"),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(6704)),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  ItemNo: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Consumables1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsIDAssets

Returns a list of which assets a component has been checked out to

- HTTP Method: `GET`
- Endpoint: `/components/{id}/assets`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ComponentsIDAssets(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsIDCheckout

Check an accessory out to an asset

- HTTP Method: `POST`
- Endpoint: `/components/{id}/checkout`

**Parameters**

| Name                        | Type                        | Required | Description                 |
| :-------------------------- | :-------------------------- | :------- | :-------------------------- |
| ctx                         | Context                     | ✅       | Default go language context |
| id                          | string                      | ✅       |                             |
| componentsIDCheckoutRequest | ComponentsIDCheckoutRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ComponentsIDCheckoutRequest{
  AssignedTo: snipeitrestapisdk.Nullable[float64](float64(4972)),
  AssignedQty: snipeitrestapisdk.Nullable[float64](float64(2309)),
}

response, err := client.SnipeItRestAPISDK1.ComponentsIDCheckout(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsIDCheckin

Check a component back in from an asset

- HTTP Method: `POST`
- Endpoint: `/components/{id}/checkin`

**Parameters**

| Name                       | Type                       | Required | Description                 |
| :------------------------- | :------------------------- | :------- | :-------------------------- |
| ctx                        | Context                    | ✅       | Default go language context |
| id                         | string                     | ✅       |                             |
| componentsIDCheckinRequest | ComponentsIDCheckinRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ComponentsIDCheckinRequest{
  CheckinQty: snipeitrestapisdk.Nullable[float64](float64(3808)),
}

response, err := client.SnipeItRestAPISDK1.ComponentsIDCheckin(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsID

Get the details on a component

- HTTP Method: `GET`
- Endpoint: `/components/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ComponentsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsID1

Updates a component

- HTTP Method: `PUT`
- Endpoint: `/components/{id}`

**Parameters**

| Name                                  | Type                                  | Required | Description                 |
| :------------------------------------ | :------------------------------------ | :------- | :-------------------------- |
| ctx                                   | Context                               | ✅       | Default go language context |
| id                                    | string                                | ✅       |                             |
| snipeItRestAPISDKComponentsIDRequest1 | SnipeItRestAPISDKComponentsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKComponentsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(4937)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(4972)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(1676)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(4535)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("2005-05-17"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(5767.267526720331)),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(1103)),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ComponentsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsID2

Updates a some details of a component

- HTTP Method: `PATCH`
- Endpoint: `/components/{id}`

**Parameters**

| Name                                  | Type                                  | Required | Description                 |
| :------------------------------------ | :------------------------------------ | :------- | :-------------------------- |
| ctx                                   | Context                               | ✅       | Default go language context |
| id                                    | string                                | ✅       |                             |
| snipeItRestAPISDKComponentsIDRequest2 | SnipeItRestAPISDKComponentsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKComponentsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(4937)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(4972)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(1676)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(4535)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("2005-05-17"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(5767.267526720331)),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(1103)),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ComponentsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ComponentsID3

Deletes a component

- HTTP Method: `DELETE`
- Endpoint: `/components/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ComponentsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Components

Return a listing of components

- HTTP Method: `GET`
- Endpoint: `/components`

**Parameters**

| Name   | Type                    | Required | Description                   |
| :----- | :---------------------- | :------- | :---------------------------- |
| ctx    | Context                 | ✅       | Default go language context   |
| params | ComponentsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.ComponentsRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("order_number"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  Expand: snipeitrestapisdk.Nullable[string]("false"),
}

response, err := client.SnipeItRestAPISDK1.Components(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Components1

Creates a component

- HTTP Method: `POST`
- Endpoint: `/components`

**Parameters**

| Name              | Type              | Required | Description                 |
| :---------------- | :---------------- | :------- | :-------------------------- |
| ctx               | Context           | ✅       | Default go language context |
| componentsRequest | ComponentsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ComponentsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Qty: snipeitrestapisdk.Nullable[float64](float64(7671)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(3544)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(7554)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(4559)),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1968-05-28"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(1226.4527101565413)),
  MinAmt: snipeitrestapisdk.Nullable[float64](float64(500)),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Components1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersIDRestore

Restore a soft-deleted user

- HTTP Method: `POST`
- Endpoint: `/users/{id}/restore`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersIDRestore(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersIDAssets

Get a list of assets checked out to the user

- HTTP Method: `GET`
- Endpoint: `/users/{id}/assets`

**Parameters**

| Name   | Type                       | Required | Description                   |
| :----- | :------------------------- | :------- | :---------------------------- |
| ctx    | Context                    | ✅       | Default go language context   |
| id     | string                     | ✅       |                               |
| params | UsersIDAssetsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.UsersIDAssetsRequestParams{
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  ModelID: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.UsersIDAssets(context.Background(), "id", params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersIDAccessories

Get a list of accessories checked out to the user

- HTTP Method: `GET`
- Endpoint: `/users/{id}/accessories`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersIDAccessories(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersIDLicenses

Get a list of licenses checked out to the user

- HTTP Method: `GET`
- Endpoint: `/users/{id}/licenses`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersIDLicenses(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersIDEulas

Show the accepted EULAs by a specific user

- HTTP Method: `GET`
- Endpoint: `/users/{id}/eulas`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersIDEulas(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersID

View user details

- HTTP Method: `GET`
- Endpoint: `/users/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersID1

Partially update a user, passing only the fields you want to modify

- HTTP Method: `PATCH`
- Endpoint: `/users/{id}`

**Parameters**

| Name                             | Type                             | Required | Description                 |
| :------------------------------- | :------------------------------- | :------- | :-------------------------- |
| ctx                              | Context                          | ✅       | Default go language context |
| id                               | string                           | ✅       |                             |
| snipeItRestAPISDKUsersIDRequest1 | SnipeItRestAPISDKUsersIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKUsersIDRequest1{
  FirstName: snipeitrestapisdk.Nullable[string]("string"),
  LastName: snipeitrestapisdk.Nullable[string]("string"),
  Username: snipeitrestapisdk.Nullable[string]("string"),
  Password: snipeitrestapisdk.Nullable[string]("string"),
  Email: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
  Activated: snipeitrestapisdk.Nullable[bool](true),
  Phone: snipeitrestapisdk.Nullable[string]("string"),
  Jobtitle: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(1768)),
  EmployeeNum: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(1055)),
  TwoFactorEnrolled: snipeitrestapisdk.Nullable[bool](true),
  TwoFactorOptin: snipeitrestapisdk.Nullable[bool](true),
  DepartmentID: snipeitrestapisdk.Nullable[float64](float64(9600)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(2225)),
  Remote: snipeitrestapisdk.Nullable[bool](true),
  Groups: snipeitrestapisdk.Nullable[float64](float64(5928)),
  Vip: snipeitrestapisdk.Nullable[float64](float64(40)),
  StartDate: snipeitrestapisdk.Nullable[string]("1989-03-12"),
  EndDate: snipeitrestapisdk.Nullable[string]("1986-03-30"),
  Avatar: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.UsersID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersID2

Delete a user

- HTTP Method: `DELETE`
- Endpoint: `/users/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersID2(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersID3

Update a user

- HTTP Method: `PUT`
- Endpoint: `/users/{id}`

**Parameters**

| Name                             | Type                             | Required | Description                 |
| :------------------------------- | :------------------------------- | :------- | :-------------------------- |
| ctx                              | Context                          | ✅       | Default go language context |
| id                               | string                           | ✅       |                             |
| snipeItRestAPISDKUsersIDRequest2 | SnipeItRestAPISDKUsersIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKUsersIDRequest2{
  FirstName: snipeitrestapisdk.Nullable[string]("string"),
  LastName: snipeitrestapisdk.Nullable[string]("string"),
  Username: snipeitrestapisdk.Nullable[string]("string"),
  Password: snipeitrestapisdk.Nullable[string]("string"),
  Email: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
  Activated: snipeitrestapisdk.Nullable[bool](true),
  Phone: snipeitrestapisdk.Nullable[string]("string"),
  Jobtitle: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(7410)),
  EmployeeNum: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(4526)),
  TwoFactorEnrolled: snipeitrestapisdk.Nullable[bool](true),
  TwoFactorOptin: snipeitrestapisdk.Nullable[bool](true),
  DepartmentID: snipeitrestapisdk.Nullable[float64](float64(6352)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(5629)),
  Remote: snipeitrestapisdk.Nullable[bool](true),
  Groups: snipeitrestapisdk.Nullable[float64](float64(2479)),
  Vip: snipeitrestapisdk.Nullable[float64](float64(44)),
  StartDate: snipeitrestapisdk.Nullable[string]("1996-11-04"),
  EndDate: snipeitrestapisdk.Nullable[string]("1964-02-13"),
}

response, err := client.SnipeItRestAPISDK1.UsersID3(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## UsersMe

Get details on the current user accessing the API

- HTTP Method: `GET`
- Endpoint: `/users/me`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.UsersMe(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Users

List users

- HTTP Method: `GET`
- Endpoint: `/users`

**Parameters**

| Name   | Type               | Required | Description                   |
| :----- | :----------------- | :------- | :---------------------------- |
| ctx    | Context            | ✅       | Default go language context   |
| params | UsersRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.UsersRequestParams{
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  FirstName: snipeitrestapisdk.Nullable[string]("string"),
  LastName: snipeitrestapisdk.Nullable[string]("string"),
  Username: snipeitrestapisdk.Nullable[string]("string"),
  Email: snipeitrestapisdk.Nullable[string]("string"),
  EmployeeNum: snipeitrestapisdk.Nullable[string]("string"),
  State: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
  GroupID: snipeitrestapisdk.Nullable[string]("697"),
  DepartmentID: snipeitrestapisdk.Nullable[string]("697"),
  CompanyID: snipeitrestapisdk.Nullable[string]("697"),
  LocationID: snipeitrestapisdk.Nullable[string]("697"),
  Deleted: snipeitrestapisdk.Nullable[string]("false"),
  All: snipeitrestapisdk.Nullable[string]("false"),
  LdapImport: snipeitrestapisdk.Nullable[string]("false"),
  AssetsCount: snipeitrestapisdk.Nullable[string]("697"),
  LicensesCount: snipeitrestapisdk.Nullable[string]("697"),
  AccessoriesCount: snipeitrestapisdk.Nullable[string]("697"),
  ConsumablesCount: snipeitrestapisdk.Nullable[string]("697"),
  Remote: snipeitrestapisdk.Nullable[string]("false"),
  Vip: snipeitrestapisdk.Nullable[string]("true"),
  StartDate: snipeitrestapisdk.Nullable[string]("2023-09-30"),
  EndDate: snipeitrestapisdk.Nullable[string]("2023-09-30"),
  Filter: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Users(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Users1

Create a new user

- HTTP Method: `POST`
- Endpoint: `/users`

**Parameters**

| Name         | Type         | Required | Description                 |
| :----------- | :----------- | :------- | :-------------------------- |
| ctx          | Context      | ✅       | Default go language context |
| usersRequest | UsersRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.UsersRequest{
  FirstName: snipeitrestapisdk.Nullable[string]("string"),
  Username: snipeitrestapisdk.Nullable[string]("string"),
  Password: snipeitrestapisdk.Nullable[string]("string"),
  PasswordConfirmation: snipeitrestapisdk.Nullable[string]("string"),
  LastName: snipeitrestapisdk.Nullable[string]("string"),
  Email: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
  Activated: snipeitrestapisdk.Nullable[bool](true),
  Phone: snipeitrestapisdk.Nullable[string]("string"),
  Jobtitle: snipeitrestapisdk.Nullable[string]("string"),
  ManagerID: snipeitrestapisdk.Nullable[float64](float64(632)),
  EmployeeNum: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(3141)),
  TwoFactorEnrolled: snipeitrestapisdk.Nullable[bool](true),
  TwoFactorOptin: snipeitrestapisdk.Nullable[bool](true),
  DepartmentID: snipeitrestapisdk.Nullable[float64](float64(1455)),
  LocationID: snipeitrestapisdk.Nullable[float64](float64(6186)),
  Remote: snipeitrestapisdk.Nullable[bool](true),
  Groups: snipeitrestapisdk.Nullable[any]([]byte{}),
  AutoassignLicenses: snipeitrestapisdk.Nullable[bool](true),
  Vip: snipeitrestapisdk.Nullable[bool](true),
  StartDate: snipeitrestapisdk.Nullable[string]("1950-05-03"),
  EndDate: snipeitrestapisdk.Nullable[string]("2003-06-28"),
}

response, err := client.SnipeItRestAPISDK1.Users1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## StatuslabelsIDAssetlist

View assets with a specific status label

- HTTP Method: `GET`
- Endpoint: `/statuslabels/{id}/assetlist`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.StatuslabelsIDAssetlist(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## StatuslabelsID

View a status label

- HTTP Method: `GET`
- Endpoint: `/statuslabels/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.StatuslabelsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## StatuslabelsID1

Updates a status label

- HTTP Method: `PUT`
- Endpoint: `/statuslabels/{id}`

**Parameters**

| Name                                    | Type                                    | Required | Description                 |
| :-------------------------------------- | :-------------------------------------- | :------- | :-------------------------- |
| ctx                                     | Context                                 | ✅       | Default go language context |
| id                                      | string                                  | ✅       |                             |
| snipeItRestAPISDKStatuslabelsIDRequest1 | SnipeItRestAPISDKStatuslabelsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKStatuslabelsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Type: snipeitrestapisdk.Nullable[string]("deployable"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Color: snipeitrestapisdk.Nullable[string]("string"),
  ShowInNav: snipeitrestapisdk.Nullable[bool](true),
  DefaultLabel: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.StatuslabelsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## StatuslabelsID2

Updates selected fields in a status label

- HTTP Method: `PATCH`
- Endpoint: `/statuslabels/{id}`

**Parameters**

| Name                                    | Type                                    | Required | Description                 |
| :-------------------------------------- | :-------------------------------------- | :------- | :-------------------------- |
| ctx                                     | Context                                 | ✅       | Default go language context |
| id                                      | string                                  | ✅       |                             |
| snipeItRestAPISDKStatuslabelsIDRequest2 | SnipeItRestAPISDKStatuslabelsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKStatuslabelsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Type: snipeitrestapisdk.Nullable[string]("deployable"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Color: snipeitrestapisdk.Nullable[string]("string"),
  ShowInNav: snipeitrestapisdk.Nullable[bool](true),
  DefaultLabel: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.StatuslabelsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## StatuslabelsID3

Delete a status label

- HTTP Method: `DELETE`
- Endpoint: `/statuslabels/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.StatuslabelsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Statuslabels

Retrieve a list of status labels

- HTTP Method: `GET`
- Endpoint: `/statuslabels`

**Parameters**

| Name   | Type                      | Required | Description                   |
| :----- | :------------------------ | :------- | :---------------------------- |
| ctx    | Context                   | ✅       | Default go language context   |
| params | StatuslabelsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.StatuslabelsRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("asc"),
  StatusType: snipeitrestapisdk.Nullable[string]("undeployable"),
}

response, err := client.SnipeItRestAPISDK1.Statuslabels(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Statuslabels1

Create a new status label

- HTTP Method: `POST`
- Endpoint: `/statuslabels`

**Parameters**

| Name                | Type                | Required | Description                 |
| :------------------ | :------------------ | :------- | :-------------------------- |
| ctx                 | Context             | ✅       | Default go language context |
| statuslabelsRequest | StatuslabelsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.StatuslabelsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Type: snipeitrestapisdk.Nullable[string]("deployable"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Color: snipeitrestapisdk.Nullable[string]("string"),
  ShowInNav: snipeitrestapisdk.Nullable[bool](true),
  DefaultLabel: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.Statuslabels1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsIDFilesFileID

- HTTP Method: `DELETE`
- Endpoint: `/models/{id}/files/{file_id}`

**Parameters**

| Name   | Type    | Required | Description                 |
| :----- | :------ | :------- | :-------------------------- |
| ctx    | Context | ✅       | Default go language context |
| id     | string  | ✅       |                             |
| fileID | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ModelsIDFilesFileID(context.Background(), "id", "file_id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsIDFiles

Retrieve a model's files by model ID

- HTTP Method: `GET`
- Endpoint: `/models/{id}/files`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ModelsIDFiles(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsIDFiles1

Upload one or more files to a model

- HTTP Method: `POST`
- Endpoint: `/models/{id}/files`

**Parameters**

| Name                 | Type                 | Required | Description                 |
| :------------------- | :------------------- | :------- | :-------------------------- |
| ctx                  | Context              | ✅       | Default go language context |
| id                   | string               | ✅       |                             |
| modelsIDFilesRequest | ModelsIDFilesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ModelsIDFilesRequest{
  File: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ModelsIDFiles1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsID

Retrieve the specific details of a model by id

- HTTP Method: `GET`
- Endpoint: `/models/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ModelsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsID1

Update a model

- HTTP Method: `PUT`
- Endpoint: `/models/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKModelsIDRequest1 | SnipeItRestAPISDKModelsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKModelsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(8302)),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(894)),
  FieldsetID: snipeitrestapisdk.Nullable[float64](float64(9638)),
  Eol: snipeitrestapisdk.Nullable[float64](float64(854)),
  DepreciationID: snipeitrestapisdk.Nullable[float64](float64(7725)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.ModelsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsID2

Update a model

- HTTP Method: `PATCH`
- Endpoint: `/models/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKModelsIDRequest2 | SnipeItRestAPISDKModelsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKModelsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  FieldsetID: snipeitrestapisdk.Nullable[float64](float64(7058)),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(4158)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(1700)),
  DepreciationID: snipeitrestapisdk.Nullable[float64](float64(1552)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  Requestable: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.ModelsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ModelsID3

Delete a model

- HTTP Method: `DELETE`
- Endpoint: `/models/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ModelsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Models

Returns a list of models

- HTTP Method: `GET`
- Endpoint: `/models`

**Parameters**

| Name   | Type                | Required | Description                   |
| :----- | :------------------ | :------- | :---------------------------- |
| ctx    | Context             | ✅       | Default go language context   |
| params | ModelsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.ModelsRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("asc"),
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  DepreciationID: snipeitrestapisdk.Nullable[string]("697"),
  Requestable: snipeitrestapisdk.Nullable[string]("true"),
}

response, err := client.SnipeItRestAPISDK1.Models(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Models1

Create a model

- HTTP Method: `POST`
- Endpoint: `/models`

**Parameters**

| Name          | Type          | Required | Description                 |
| :------------ | :------------ | :------- | :-------------------------- |
| ctx           | Context       | ✅       | Default go language context |
| modelsRequest | ModelsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ModelsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(3830)),
  ModelNumber: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(2516)),
  Eol: snipeitrestapisdk.Nullable[float64](float64(6493)),
  FieldsetID: snipeitrestapisdk.Nullable[float64](float64(6831)),
}

response, err := client.SnipeItRestAPISDK1.Models1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesIDSeatsSeatID

Get details for one specific unique Seat ID for a particular license

- HTTP Method: `GET`
- Endpoint: `/licenses/{id}/seats/{seat_id}`

**Parameters**

| Name   | Type    | Required | Description                 |
| :----- | :------ | :------- | :-------------------------- |
| ctx    | Context | ✅       | Default go language context |
| id     | string  | ✅       |                             |
| seatID | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LicensesIDSeatsSeatID(context.Background(), "id", "seat_id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesIDSeatsSeatID1

Update user or asset a license is checked-out to (Check-in/Check-out)

- HTTP Method: `PUT`
- Endpoint: `/licenses/{id}/seats/{seat_id}`

**Parameters**

| Name                                           | Type                                           | Required | Description                 |
| :--------------------------------------------- | :--------------------------------------------- | :------- | :-------------------------- |
| ctx                                            | Context                                        | ✅       | Default go language context |
| id                                             | string                                         | ✅       |                             |
| seatID                                         | string                                         | ✅       |                             |
| snipeItRestAPISDKLicensesIDSeatsSeatIDRequest1 | SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest1{
  AssignedTo: snipeitrestapisdk.Nullable[float64](float64(3727)),
  AssetID: snipeitrestapisdk.Nullable[float64](float64(7466)),
  Note: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.LicensesIDSeatsSeatID1(context.Background(), "id", "seat_id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesIDSeatsSeatID2

Update user or asset a license is checked-out to (Check-in/Check-out)

- HTTP Method: `PATCH`
- Endpoint: `/licenses/{id}/seats/{seat_id}`

**Parameters**

| Name                                           | Type                                           | Required | Description                 |
| :--------------------------------------------- | :--------------------------------------------- | :------- | :-------------------------- |
| ctx                                            | Context                                        | ✅       | Default go language context |
| id                                             | string                                         | ✅       |                             |
| seatID                                         | string                                         | ✅       |                             |
| snipeItRestAPISDKLicensesIDSeatsSeatIDRequest2 | SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2{
  AssignedTo: snipeitrestapisdk.Nullable[float64](float64(3727)),
  AssetID: snipeitrestapisdk.Nullable[float64](float64(7466)),
  Note: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.LicensesIDSeatsSeatID2(context.Background(), "id", "seat_id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesIDSeats

Return all unique Seat ID's for a particular license

- HTTP Method: `GET`
- Endpoint: `/licenses/{id}/seats`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LicensesIDSeats(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesID

- HTTP Method: `GET`
- Endpoint: `/licenses/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LicensesID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesID1

- HTTP Method: `PUT`
- Endpoint: `/licenses/{id}`

**Parameters**

| Name                                | Type                                | Required | Description                 |
| :---------------------------------- | :---------------------------------- | :------- | :-------------------------- |
| ctx                                 | Context                             | ✅       | Default go language context |
| id                                  | string                              | ✅       |                             |
| snipeItRestAPISDKLicensesIDRequest1 | SnipeItRestAPISDKLicensesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLicensesIDRequest1{
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(8214)),
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(571)),
  ExpirationDate: snipeitrestapisdk.Nullable[string]("1978-12-12"),
  LicenseEmail: snipeitrestapisdk.Nullable[string]("string"),
  LicenseName: snipeitrestapisdk.Nullable[string]("string"),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
  Maintained: snipeitrestapisdk.Nullable[bool](true),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(126)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(590.7919875106849)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1989-09-30"),
  PurchaseOrder: snipeitrestapisdk.Nullable[string]("string"),
  Reassignable: snipeitrestapisdk.Nullable[bool](true),
  Seats: snipeitrestapisdk.Nullable[float64](float64(3592)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(1660)),
  TerminationDate: snipeitrestapisdk.Nullable[string]("1959-09-14"),
}

response, err := client.SnipeItRestAPISDK1.LicensesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesID2

- HTTP Method: `PATCH`
- Endpoint: `/licenses/{id}`

**Parameters**

| Name                                | Type                                | Required | Description                 |
| :---------------------------------- | :---------------------------------- | :------- | :-------------------------- |
| ctx                                 | Context                             | ✅       | Default go language context |
| id                                  | string                              | ✅       |                             |
| snipeItRestAPISDKLicensesIDRequest2 | SnipeItRestAPISDKLicensesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKLicensesIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryID: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(3034)),
  ExpirationDate: snipeitrestapisdk.Nullable[string]("2002-01-21"),
  LicenseEmail: snipeitrestapisdk.Nullable[string]("string"),
  LicenseName: snipeitrestapisdk.Nullable[string]("string"),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
  Maintained: snipeitrestapisdk.Nullable[bool](true),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(3461)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(9058.128147535666)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1958-01-06"),
  PurchaseOrder: snipeitrestapisdk.Nullable[string]("string"),
  Reassignable: snipeitrestapisdk.Nullable[bool](true),
  Seats: snipeitrestapisdk.Nullable[float64](float64(3195)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(7738)),
  TerminationDate: snipeitrestapisdk.Nullable[string]("2017-07-24"),
}

response, err := client.SnipeItRestAPISDK1.LicensesID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## LicensesID3

- HTTP Method: `DELETE`
- Endpoint: `/licenses/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.LicensesID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Licenses

Return a listing of licenses

- HTTP Method: `GET`
- Endpoint: `/licenses`

**Parameters**

| Name   | Type                  | Required | Description                   |
| :----- | :-------------------- | :------- | :---------------------------- |
| ctx    | Context               | ✅       | Default go language context   |
| params | LicensesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.LicensesRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  ProductKey: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  Expand: snipeitrestapisdk.Nullable[string]("false"),
  PurchaseOrder: snipeitrestapisdk.Nullable[string]("string"),
  LicenseName: snipeitrestapisdk.Nullable[string]("string"),
  LicenseEmail: snipeitrestapisdk.Nullable[string]("string"),
  ManufacturerID: snipeitrestapisdk.Nullable[string]("697"),
  SupplierID: snipeitrestapisdk.Nullable[string]("697"),
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  DepreciationID: snipeitrestapisdk.Nullable[string]("697"),
  Maintained: snipeitrestapisdk.Nullable[string]("true"),
  Deleted: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Licenses(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Licenses1

- HTTP Method: `POST`
- Endpoint: `/licenses`

**Parameters**

| Name            | Type            | Required | Description                 |
| :-------------- | :-------------- | :------- | :-------------------------- |
| ctx             | Context         | ✅       | Default go language context |
| licensesRequest | LicensesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.LicensesRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Seats: snipeitrestapisdk.Nullable[float64](float64(3633)),
  CategoryID: snipeitrestapisdk.Nullable[float64](float64(6080)),
  CompanyID: snipeitrestapisdk.Nullable[float64](float64(1821)),
  ExpirationDate: snipeitrestapisdk.Nullable[string]("1981-01-21"),
  LicenseEmail: snipeitrestapisdk.Nullable[string]("string"),
  LicenseName: snipeitrestapisdk.Nullable[string]("string"),
  Serial: snipeitrestapisdk.Nullable[string]("string"),
  Maintained: snipeitrestapisdk.Nullable[bool](true),
  ManufacturerID: snipeitrestapisdk.Nullable[float64](float64(8201)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  OrderNumber: snipeitrestapisdk.Nullable[string]("string"),
  PurchaseCost: snipeitrestapisdk.Nullable[float64](float64(1746.2737794073169)),
  PurchaseDate: snipeitrestapisdk.Nullable[string]("1993-08-24"),
  PurchaseOrder: snipeitrestapisdk.Nullable[string]("string"),
  Reassignable: snipeitrestapisdk.Nullable[bool](true),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(9632)),
  TerminationDate: snipeitrestapisdk.Nullable[string]("2016-06-27"),
}

response, err := client.SnipeItRestAPISDK1.Licenses1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CategoriesID

Return a Category by id

- HTTP Method: `GET`
- Endpoint: `/categories/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.CategoriesID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CategoriesID1

Update a Category

- HTTP Method: `PUT`
- Endpoint: `/categories/{id}`

**Parameters**

| Name                                  | Type                                  | Required | Description                 |
| :------------------------------------ | :------------------------------------ | :------- | :-------------------------- |
| ctx                                   | Context                               | ✅       | Default go language context |
| id                                    | string                                | ✅       |                             |
| snipeItRestAPISDKCategoriesIDRequest1 | SnipeItRestAPISDKCategoriesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKCategoriesIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryType: snipeitrestapisdk.Nullable[string]("asset"),
  UseDefaultEula: snipeitrestapisdk.Nullable[bool](true),
  RequireAcceptance: snipeitrestapisdk.Nullable[bool](true),
  CheckinEmail: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.CategoriesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CategoriesID2

Update a Category

- HTTP Method: `PATCH`
- Endpoint: `/categories/{id}`

**Parameters**

| Name                                  | Type                                  | Required | Description                 |
| :------------------------------------ | :------------------------------------ | :------- | :-------------------------- |
| ctx                                   | Context                               | ✅       | Default go language context |
| id                                    | string                                | ✅       |                             |
| snipeItRestAPISDKCategoriesIDRequest2 | SnipeItRestAPISDKCategoriesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKCategoriesIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryType: snipeitrestapisdk.Nullable[string]("string"),
  UseDefaultEula: snipeitrestapisdk.Nullable[bool](true),
  RequireAcceptance: snipeitrestapisdk.Nullable[bool](true),
  CheckinEmail: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.CategoriesID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## CategoriesID3

Delete a Category

- HTTP Method: `DELETE`
- Endpoint: `/categories/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.CategoriesID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Categories

List categories

- HTTP Method: `GET`
- Endpoint: `/categories`

**Parameters**

| Name   | Type                    | Required | Description                   |
| :----- | :---------------------- | :------- | :---------------------------- |
| ctx    | Context                 | ✅       | Default go language context   |
| params | CategoriesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.CategoriesRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  CategoryID: snipeitrestapisdk.Nullable[string]("697"),
  CategoryType: snipeitrestapisdk.Nullable[string]("consumable"),
  UseDefaultEula: snipeitrestapisdk.Nullable[string]("true"),
  RequireAcceptance: snipeitrestapisdk.Nullable[string]("true"),
  CheckinEmail: snipeitrestapisdk.Nullable[string]("true"),
}

response, err := client.SnipeItRestAPISDK1.Categories(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Categories1

Create a Category

- HTTP Method: `POST`
- Endpoint: `/categories`

**Parameters**

| Name              | Type              | Required | Description                 |
| :---------------- | :---------------- | :------- | :-------------------------- |
| ctx               | Context           | ✅       | Default go language context |
| categoriesRequest | CategoriesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.CategoriesRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CategoryType: snipeitrestapisdk.Nullable[string]("asset"),
  UseDefaultEula: snipeitrestapisdk.Nullable[bool](true),
  RequireAcceptance: snipeitrestapisdk.Nullable[bool](true),
  CheckinEmail: snipeitrestapisdk.Nullable[bool](true),
}

response, err := client.SnipeItRestAPISDK1.Categories1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ManufacturersID

View a manufacturer

- HTTP Method: `GET`
- Endpoint: `/manufacturers/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ManufacturersID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ManufacturersID1

Update a Manufacturer

- HTTP Method: `PUT`
- Endpoint: `/manufacturers/{id}`

**Parameters**

| Name                                     | Type                                     | Required | Description                 |
| :--------------------------------------- | :--------------------------------------- | :------- | :-------------------------- |
| ctx                                      | Context                                  | ✅       | Default go language context |
| id                                       | string                                   | ✅       |                             |
| snipeItRestAPISDKManufacturersIDRequest1 | SnipeItRestAPISDKManufacturersIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKManufacturersIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ManufacturersID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ManufacturersID2

Partially update a Manufacturer

- HTTP Method: `PATCH`
- Endpoint: `/manufacturers/{id}`

**Parameters**

| Name                                     | Type                                     | Required | Description                 |
| :--------------------------------------- | :--------------------------------------- | :------- | :-------------------------- |
| ctx                                      | Context                                  | ✅       | Default go language context |
| id                                       | string                                   | ✅       |                             |
| snipeItRestAPISDKManufacturersIDRequest2 | SnipeItRestAPISDKManufacturersIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKManufacturersIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.ManufacturersID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ManufacturersID3

Delete a manufacturer

- HTTP Method: `DELETE`
- Endpoint: `/manufacturers/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.ManufacturersID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Manufacturers

- HTTP Method: `GET`
- Endpoint: `/manufacturers`

**Parameters**

| Name   | Type                       | Required | Description                   |
| :----- | :------------------------- | :------- | :---------------------------- |
| ctx    | Context                    | ✅       | Default go language context   |
| params | ManufacturersRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.ManufacturersRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  URL: snipeitrestapisdk.Nullable[string]("string"),
  SupportURL: snipeitrestapisdk.Nullable[string]("string"),
  SupportPhone: snipeitrestapisdk.Nullable[string]("string"),
  SupportEmail: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Manufacturers(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Manufacturers1

Create a manufacturer

- HTTP Method: `POST`
- Endpoint: `/manufacturers`

**Parameters**

| Name                 | Type                 | Required | Description                 |
| :------------------- | :------------------- | :------- | :-------------------------- |
| ctx                  | Context              | ✅       | Default go language context |
| manufacturersRequest | ManufacturersRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.ManufacturersRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Manufacturers1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## SuppliersID

- HTTP Method: `GET`
- Endpoint: `/suppliers/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.SuppliersID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Suppliers

- HTTP Method: `GET`
- Endpoint: `/suppliers`

**Parameters**

| Name   | Type                   | Required | Description                   |
| :----- | :--------------------- | :------- | :---------------------------- |
| ctx    | Context                | ✅       | Default go language context   |
| params | SuppliersRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.SuppliersRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Address: snipeitrestapisdk.Nullable[string]("string"),
  Address2: snipeitrestapisdk.Nullable[string]("string"),
  City: snipeitrestapisdk.Nullable[string]("string"),
  Zip: snipeitrestapisdk.Nullable[string]("string"),
  Country: snipeitrestapisdk.Nullable[string]("string"),
  Fax: snipeitrestapisdk.Nullable[string]("string"),
  Email: snipeitrestapisdk.Nullable[string]("string"),
  URL: snipeitrestapisdk.Nullable[string]("string"),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Suppliers(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## MaintenancesID

Update selected fields in an existing maintenance

- HTTP Method: `PUT`
- Endpoint: `/maintenances/{id}`

**Parameters**

| Name                                    | Type                                    | Required | Description                 |
| :-------------------------------------- | :-------------------------------------- | :------- | :-------------------------- |
| ctx                                     | Context                                 | ✅       | Default go language context |
| id                                      | string                                  | ✅       |                             |
| snipeItRestAPISDKMaintenancesIDRequest1 | SnipeItRestAPISDKMaintenancesIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKMaintenancesIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  AssetID: snipeitrestapisdk.Nullable[float64](float64(9809)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(1496)),
  MaintenanceTypeID: snipeitrestapisdk.Nullable[float64](float64(2446)),
  StartDate: snipeitrestapisdk.Nullable[string]("2018-05-06"),
  IsWarranty: snipeitrestapisdk.Nullable[bool](true),
  Cost: snipeitrestapisdk.Nullable[float64](float64(6338.866928080827)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  CompletionDate: snipeitrestapisdk.Nullable[string]("1951-05-29"),
}

response, err := client.SnipeItRestAPISDK1.MaintenancesID(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## MaintenancesID1

Update selected fields in an existing maintenance

- HTTP Method: `PATCH`
- Endpoint: `/maintenances/{id}`

**Parameters**

| Name                                    | Type                                    | Required | Description                 |
| :-------------------------------------- | :-------------------------------------- | :------- | :-------------------------- |
| ctx                                     | Context                                 | ✅       | Default go language context |
| id                                      | string                                  | ✅       |                             |
| snipeItRestAPISDKMaintenancesIDRequest2 | SnipeItRestAPISDKMaintenancesIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKMaintenancesIDRequest2{
  MaintenanceTypeID: snipeitrestapisdk.Nullable[float64](float64(6922)),
  Name: snipeitrestapisdk.Nullable[string]("string"),
  AssetID: snipeitrestapisdk.Nullable[float64](float64(1565)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(8276)),
  IsWarranty: snipeitrestapisdk.Nullable[bool](true),
  Cost: snipeitrestapisdk.Nullable[float64](float64(1155.8200627678405)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  StartDate: snipeitrestapisdk.Nullable[string]("1957-08-20"),
  CompletionDate: snipeitrestapisdk.Nullable[string]("2026-02-17"),
}

response, err := client.SnipeItRestAPISDK1.MaintenancesID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## MaintenancesID2

Delete a maintenance

- HTTP Method: `DELETE`
- Endpoint: `/maintenances/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.MaintenancesID2(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Maintenances

List asset maintenances

- HTTP Method: `GET`
- Endpoint: `/maintenances`

**Parameters**

| Name   | Type                      | Required | Description                   |
| :----- | :------------------------ | :------- | :---------------------------- |
| ctx    | Context                   | ✅       | Default go language context   |
| params | MaintenancesRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.MaintenancesRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("50"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
  Order: snipeitrestapisdk.Nullable[string]("string"),
  AssetID: snipeitrestapisdk.Nullable[string]("697"),
}

response, err := client.SnipeItRestAPISDK1.Maintenances(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Maintenances1

Create a new maintenance

- HTTP Method: `POST`
- Endpoint: `/maintenances`

**Parameters**

| Name                | Type                | Required | Description                 |
| :------------------ | :------------------ | :------- | :-------------------------- |
| ctx                 | Context             | ✅       | Default go language context |
| maintenancesRequest | MaintenancesRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.MaintenancesRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  AssetID: snipeitrestapisdk.Nullable[float64](float64(9809)),
  SupplierID: snipeitrestapisdk.Nullable[float64](float64(1496)),
  MaintenanceTypeID: snipeitrestapisdk.Nullable[float64](float64(2446)),
  StartDate: snipeitrestapisdk.Nullable[string]("2018-05-06"),
  IsWarranty: snipeitrestapisdk.Nullable[bool](true),
  Cost: snipeitrestapisdk.Nullable[float64](float64(6338.866928080827)),
  Notes: snipeitrestapisdk.Nullable[string]("string"),
  CompletionDate: snipeitrestapisdk.Nullable[string]("1951-05-29"),
}

response, err := client.SnipeItRestAPISDK1.Maintenances1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## DepartmentsID

View a department

- HTTP Method: `GET`
- Endpoint: `/departments/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.DepartmentsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## DepartmentsID1

Edit a department

- HTTP Method: `PUT`
- Endpoint: `/departments/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKDepartmentsIDRequest1 | SnipeItRestAPISDKDepartmentsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKDepartmentsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.DepartmentsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## DepartmentsID2

Edit a department

- HTTP Method: `PATCH`
- Endpoint: `/departments/{id}`

**Parameters**

| Name                                   | Type                                   | Required | Description                 |
| :------------------------------------- | :------------------------------------- | :------- | :-------------------------- |
| ctx                                    | Context                                | ✅       | Default go language context |
| id                                     | string                                 | ✅       |                             |
| snipeItRestAPISDKDepartmentsIDRequest2 | SnipeItRestAPISDKDepartmentsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKDepartmentsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.DepartmentsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## DepartmentsID3

Delete a department

- HTTP Method: `DELETE`
- Endpoint: `/departments/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.DepartmentsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Departments

List departments

- HTTP Method: `GET`
- Endpoint: `/departments`

**Parameters**

| Name   | Type                     | Required | Description                   |
| :----- | :----------------------- | :------- | :---------------------------- |
| ctx    | Context                  | ✅       | Default go language context   |
| params | DepartmentsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.DepartmentsRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  CompanyID: snipeitrestapisdk.Nullable[string]("697"),
  ManagerID: snipeitrestapisdk.Nullable[string]("697"),
  LocationID: snipeitrestapisdk.Nullable[string]("697"),
}

response, err := client.SnipeItRestAPISDK1.Departments(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Departments1

Create a department

- HTTP Method: `POST`
- Endpoint: `/departments`

**Parameters**

| Name               | Type               | Required | Description                 |
| :----------------- | :----------------- | :------- | :-------------------------- |
| ctx                | Context            | ✅       | Default go language context |
| departmentsRequest | DepartmentsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.DepartmentsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Departments1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## GroupsID

Return a group

- HTTP Method: `GET`
- Endpoint: `/groups/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.GroupsID(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## GroupsID1

Edit a group

- HTTP Method: `PUT`
- Endpoint: `/groups/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKGroupsIDRequest1 | SnipeItRestAPISDKGroupsIDRequest1 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKGroupsIDRequest1{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.GroupsID1(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## GroupsID2

Partially edit a group

- HTTP Method: `PATCH`
- Endpoint: `/groups/{id}`

**Parameters**

| Name                              | Type                              | Required | Description                 |
| :-------------------------------- | :-------------------------------- | :------- | :-------------------------- |
| ctx                               | Context                           | ✅       | Default go language context |
| id                                | string                            | ✅       |                             |
| snipeItRestAPISDKGroupsIDRequest2 | SnipeItRestAPISDKGroupsIDRequest2 | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.SnipeItRestAPISDKGroupsIDRequest2{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.GroupsID2(context.Background(), "id", request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## GroupsID3

Delete a group

- HTTP Method: `DELETE`
- Endpoint: `/groups/{id}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| id   | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.GroupsID3(context.Background(), "id")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Groups

- HTTP Method: `GET`
- Endpoint: `/groups`

**Parameters**

| Name   | Type                | Required | Description                   |
| :----- | :------------------ | :------- | :---------------------------- |
| ctx    | Context             | ✅       | Default go language context   |
| params | GroupsRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.GroupsRequestParams{
  Name: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Groups(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## Groups1

Create a group

- HTTP Method: `POST`
- Endpoint: `/groups`

**Parameters**

| Name          | Type          | Required | Description                 |
| :------------ | :------------ | :------- | :-------------------------- |
| ctx           | Context       | ✅       | Default go language context |
| groupsRequest | GroupsRequest | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


request := snipeitrestapisdk1.GroupsRequest{
  Name: snipeitrestapisdk.Nullable[string]("string"),
  Permissions: snipeitrestapisdk.Nullable[string]("string"),
}

response, err := client.SnipeItRestAPISDK1.Groups1(context.Background(), request)
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## SettingsBackupsDownloadFile

- HTTP Method: `GET`
- Endpoint: `/settings/backups/download/{file}`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |
| file | string  | ✅       |                             |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.SettingsBackupsDownloadFile(context.Background(), "file")
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## SettingsBackups

- HTTP Method: `GET`
- Endpoint: `/settings/backups`

**Parameters**

| Name | Type    | Required | Description                 |
| :--- | :------ | :------- | :-------------------------- |
| ctx  | Context | ✅       | Default go language context |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

response, err := client.SnipeItRestAPISDK1.SettingsBackups(context.Background())
if err != nil {
  panic(err)
}

fmt.Println(response)
```

## ReportsActivity

- HTTP Method: `GET`
- Endpoint: `/reports/activity`

**Parameters**

| Name   | Type                         | Required | Description                   |
| :----- | :--------------------------- | :------- | :---------------------------- |
| ctx    | Context                      | ✅       | Default go language context   |
| params | ReportsActivityRequestParams | ✅       | Additional request parameters |

**Return Type**

`[]byte`

**Example Usage Code Snippet**

```go
import (
  "fmt"
  "encoding/json"
  "context"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  "github.com/thecodeboy12/snipe-it-rest-api-sdk/snipeitrestapisdk1"
)

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("ACCESS_TOKEN")
client := snipeitrestapisdk.NewSnipeItRestAPISDK(config)


params := snipeitrestapisdk1.ReportsActivityRequestParams{
  Limit: snipeitrestapisdk.Nullable[string]("2"),
  Offset: snipeitrestapisdk.Nullable[string]("0"),
  Search: snipeitrestapisdk.Nullable[string]("string"),
  TargetType: snipeitrestapisdk.Nullable[string]("string"),
  TargetID: snipeitrestapisdk.Nullable[string]("697"),
  ItemType: snipeitrestapisdk.Nullable[string]("component"),
  ItemID: snipeitrestapisdk.Nullable[string]("697"),
  ActionType: snipeitrestapisdk.Nullable[string]("checkin from"),
  Order: snipeitrestapisdk.Nullable[string]("desc"),
  Sort: snipeitrestapisdk.Nullable[string]("created_at"),
}

response, err := client.SnipeItRestAPISDK1.ReportsActivity(context.Background(), params)
if err != nil {
  panic(err)
}

fmt.Println(response)
```
