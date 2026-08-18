# SnipeItRestAPISDK Go SDK 1.0.0

Welcome to the SnipeItRestAPISDK SDK documentation. This guide will help you get started with integrating and using the SnipeItRestAPISDK SDK in your project.

## Versions

- SDK version: `1.0.0`

## Table of Contents

- [Setup & Configuration](#setup--configuration)
  - [Supported Language Versions](#supported-language-versions)
- [Authentication](#authentication)
  - [Access Token Authentication](#access-token-authentication)
- [Setting a Custom Timeout](#setting-a-custom-timeout)
- [Sample Usage](#sample-usage)
- [Services](#services)
  - [Response Wrappers](#response-wrappers)
- [Models](#models)

# Setup & Configuration

## Supported Language Versions

This SDK is compatible with the following versions: `Go >= 1.19.0`

## Authentication

### Access Token Authentication

The snipe-it-rest-api-sdk API uses an Access Token for authentication.

This token must be provided to authenticate your requests to the API.

#### Setting the Access Token

When you initialize the SDK, you can set the access token as follows:

```go
import (
    "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  )

config := snipeitrestapisdk.NewConfig()
config.SetAccessToken("YOUR-TOKEN")

sdk := snipeitrestapisdk.NewSnipeItRestAPISDK(config)
```

If you need to set or update the access token after initializing the SDK, you can use:

```go
import (
    "github.com/thecodeboy12/snipe-it-rest-api-sdk"
  )

config := snipeitrestapisdk.NewConfig()

sdk := snipeitrestapisdk.NewSnipeItRestAPISDK(config)
sdk.SetAccessToken("YOUR-TOKEN")
```

## Setting a Custom Timeout

You can set a custom timeout for the SDK's HTTP requests as follows:

```go
import "time"

config := snipeitrestapisdk.NewConfig()

sdk := snipeitrestapisdk.NewSnipeItRestAPISDK(config)

sdk.SetTimeout(10 * time.Second)
```

# Sample Usage

Below is a comprehensive example demonstrating how to authenticate and call a simple endpoint:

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

## Services

The SDK provides various services to interact with the API.

<details>
<summary>Below is a list of all available services with links to their detailed documentation:</summary>

| Name                                                                  |
| :-------------------------------------------------------------------- |
| [SnipeItRestAPISDK1](documentation/services/snipe_it_rest_api_sdk.md) |

</details>

### Response Wrappers

All services use response wrappers to provide a consistent interface to return the responses from the API.

The response wrapper itself is a generic struct that contains the response data and metadata.

<details>
<summary>Below are the response wrappers used in the SDK:</summary>

#### `SnipeItRestAPISDKResponse[T]`

This response wrapper is used to return the response data from the API. It contains the following fields:

| Name     | Type                                | Description                                 |
| :------- | :---------------------------------- | :------------------------------------------ |
| Data     | `T`                                 | The body of the API response                |
| Metadata | `SnipeItRestAPISDKResponseMetadata` | Status code and headers returned by the API |

#### `SnipeItRestAPISDKError[T]`

This response wrapper is used to return an error. It contains the following fields:

| Name     | Type                             | Description                                                       |
| :------- | :------------------------------- | :---------------------------------------------------------------- |
| Err      | `error`                          | The error that occurred                                           |
| Data     | `*T`                             | The deserialized error response data (nil if unmarshaling failed) |
| Body     | `[]byte`                         | The raw body of the API response                                  |
| Metadata | `SnipeItRestAPISDKErrorMetadata` | Status code and headers returned by the API                       |

#### `SnipeItRestAPISDKResponseMetadata`

This struct is shared by both response wrappers and contains the following fields:

| Name       | Type                | Description                                      |
| :--------- | :------------------ | :----------------------------------------------- |
| Headers    | `map[string]string` | A map containing the headers returned by the API |
| StatusCode | `int`               | The status code returned by the API              |

</details>

## Models

The SDK includes several models that represent the data structures used in API requests and responses. These models help in organizing and managing the data efficiently.

<details>
<summary>Below is a list of all available models with links to their detailed documentation:</summary>

| Name                                                                                                                                | Description |
| :---------------------------------------------------------------------------------------------------------------------------------- | :---------- |
| [HardwareIDCheckoutRequest](documentation/models/hardware_id_checkout_request.md)                                                   |             |
| [HardwareIDCheckinRequest](documentation/models/hardware_id_checkin_request.md)                                                     |             |
| [HardwareIDFilesRequest](documentation/models/hardware_id_files_request.md)                                                         |             |
| [SnipeItRestAPISDKHardwareIDRequest1](documentation/models/snipe_it_rest_api_sdk_hardware_id_request_1.md)                          |             |
| [SnipeItRestAPISDKHardwareIDRequest2](documentation/models/snipe_it_rest_api_sdk_hardware_id_request_2.md)                          |             |
| [HardwareAuditRequest](documentation/models/hardware_audit_request.md)                                                              |             |
| [HardwareRequest](documentation/models/hardware_request.md)                                                                         |             |
| [FieldsIDAssociateRequest](documentation/models/fields_id_associate_request.md)                                                     |             |
| [FieldsIDDisassociateRequest](documentation/models/fields_id_disassociate_request.md)                                               |             |
| [SnipeItRestAPISDKFieldsIDRequest1](documentation/models/snipe_it_rest_api_sdk_fields_id_request_1.md)                              |             |
| [SnipeItRestAPISDKFieldsIDRequest2](documentation/models/snipe_it_rest_api_sdk_fields_id_request_2.md)                              |             |
| [FieldsRequest](documentation/models/fields_request.md)                                                                             |             |
| [FieldsetsIDRequest](documentation/models/fieldsets_id_request.md)                                                                  |             |
| [FieldsetsRequest](documentation/models/fieldsets_request.md)                                                                       |             |
| [SnipeItRestAPISDKCompaniesIDRequest1](documentation/models/snipe_it_rest_api_sdk_companies_id_request_1.md)                        |             |
| [SnipeItRestAPISDKCompaniesIDRequest2](documentation/models/snipe_it_rest_api_sdk_companies_id_request_2.md)                        |             |
| [CompaniesRequest](documentation/models/companies_request.md)                                                                       |             |
| [SnipeItRestAPISDKLocationsIDRequest1](documentation/models/snipe_it_rest_api_sdk_locations_id_request_1.md)                        |             |
| [SnipeItRestAPISDKLocationsIDRequest2](documentation/models/snipe_it_rest_api_sdk_locations_id_request_2.md)                        |             |
| [LocationsRequest](documentation/models/locations_request.md)                                                                       |             |
| [AccessoriesIDCheckoutRequest](documentation/models/accessories_id_checkout_request.md)                                             |             |
| [SnipeItRestAPISDKAccessoriesIDRequest1](documentation/models/snipe_it_rest_api_sdk_accessories_id_request_1.md)                    |             |
| [SnipeItRestAPISDKAccessoriesIDRequest2](documentation/models/snipe_it_rest_api_sdk_accessories_id_request_2.md)                    |             |
| [AccessoriesRequest](documentation/models/accessories_request.md)                                                                   |             |
| [ConsumablesIDCheckoutRequest](documentation/models/consumables_id_checkout_request.md)                                             |             |
| [SnipeItRestAPISDKConsumablesIDRequest1](documentation/models/snipe_it_rest_api_sdk_consumables_id_request_1.md)                    |             |
| [SnipeItRestAPISDKConsumablesIDRequest2](documentation/models/snipe_it_rest_api_sdk_consumables_id_request_2.md)                    |             |
| [ConsumablesRequest](documentation/models/consumables_request.md)                                                                   |             |
| [ComponentsIDCheckoutRequest](documentation/models/components_id_checkout_request.md)                                               |             |
| [ComponentsIDCheckinRequest](documentation/models/components_id_checkin_request.md)                                                 |             |
| [SnipeItRestAPISDKComponentsIDRequest1](documentation/models/snipe_it_rest_api_sdk_components_id_request_1.md)                      |             |
| [SnipeItRestAPISDKComponentsIDRequest2](documentation/models/snipe_it_rest_api_sdk_components_id_request_2.md)                      |             |
| [ComponentsRequest](documentation/models/components_request.md)                                                                     |             |
| [SnipeItRestAPISDKUsersIDRequest1](documentation/models/snipe_it_rest_api_sdk_users_id_request_1.md)                                |             |
| [SnipeItRestAPISDKUsersIDRequest2](documentation/models/snipe_it_rest_api_sdk_users_id_request_2.md)                                |             |
| [UsersRequest](documentation/models/users_request.md)                                                                               |             |
| [SnipeItRestAPISDKStatuslabelsIDRequest1](documentation/models/snipe_it_rest_api_sdk_statuslabels_id_request_1.md)                  |             |
| [SnipeItRestAPISDKStatuslabelsIDRequest2](documentation/models/snipe_it_rest_api_sdk_statuslabels_id_request_2.md)                  |             |
| [StatuslabelsRequest](documentation/models/statuslabels_request.md)                                                                 |             |
| [ModelsIDFilesRequest](documentation/models/models_id_files_request.md)                                                             |             |
| [SnipeItRestAPISDKModelsIDRequest1](documentation/models/snipe_it_rest_api_sdk_models_id_request_1.md)                              |             |
| [SnipeItRestAPISDKModelsIDRequest2](documentation/models/snipe_it_rest_api_sdk_models_id_request_2.md)                              |             |
| [ModelsRequest](documentation/models/models_request.md)                                                                             |             |
| [SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest1](documentation/models/snipe_it_rest_api_sdk_licenses_id_seats_seat_id_request_1.md) |             |
| [SnipeItRestAPISDKLicensesIDSeatsSeatIDRequest2](documentation/models/snipe_it_rest_api_sdk_licenses_id_seats_seat_id_request_2.md) |             |
| [SnipeItRestAPISDKLicensesIDRequest1](documentation/models/snipe_it_rest_api_sdk_licenses_id_request_1.md)                          |             |
| [SnipeItRestAPISDKLicensesIDRequest2](documentation/models/snipe_it_rest_api_sdk_licenses_id_request_2.md)                          |             |
| [LicensesRequest](documentation/models/licenses_request.md)                                                                         |             |
| [SnipeItRestAPISDKCategoriesIDRequest1](documentation/models/snipe_it_rest_api_sdk_categories_id_request_1.md)                      |             |
| [SnipeItRestAPISDKCategoriesIDRequest2](documentation/models/snipe_it_rest_api_sdk_categories_id_request_2.md)                      |             |
| [CategoriesRequest](documentation/models/categories_request.md)                                                                     |             |
| [SnipeItRestAPISDKManufacturersIDRequest1](documentation/models/snipe_it_rest_api_sdk_manufacturers_id_request_1.md)                |             |
| [SnipeItRestAPISDKManufacturersIDRequest2](documentation/models/snipe_it_rest_api_sdk_manufacturers_id_request_2.md)                |             |
| [ManufacturersRequest](documentation/models/manufacturers_request.md)                                                               |             |
| [SnipeItRestAPISDKMaintenancesIDRequest1](documentation/models/snipe_it_rest_api_sdk_maintenances_id_request_1.md)                  |             |
| [SnipeItRestAPISDKMaintenancesIDRequest2](documentation/models/snipe_it_rest_api_sdk_maintenances_id_request_2.md)                  |             |
| [MaintenancesRequest](documentation/models/maintenances_request.md)                                                                 |             |
| [SnipeItRestAPISDKDepartmentsIDRequest1](documentation/models/snipe_it_rest_api_sdk_departments_id_request_1.md)                    |             |
| [SnipeItRestAPISDKDepartmentsIDRequest2](documentation/models/snipe_it_rest_api_sdk_departments_id_request_2.md)                    |             |
| [DepartmentsRequest](documentation/models/departments_request.md)                                                                   |             |
| [SnipeItRestAPISDKGroupsIDRequest1](documentation/models/snipe_it_rest_api_sdk_groups_id_request_1.md)                              |             |
| [SnipeItRestAPISDKGroupsIDRequest2](documentation/models/snipe_it_rest_api_sdk_groups_id_request_2.md)                              |             |
| [GroupsRequest](documentation/models/groups_request.md)                                                                             |             |

</details>
