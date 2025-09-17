# \OpsgenieIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOpsgenieService**](OpsgenieIntegrationAPI.md#CreateOpsgenieService) | **Post** /api/v2/integration/opsgenie/services | Create a new service object
[**DeleteOpsgenieService**](OpsgenieIntegrationAPI.md#DeleteOpsgenieService) | **Delete** /api/v2/integration/opsgenie/services/{integration_service_id} | Delete a single service object
[**GetOpsgenieService**](OpsgenieIntegrationAPI.md#GetOpsgenieService) | **Get** /api/v2/integration/opsgenie/services/{integration_service_id} | Get a single service object
[**ListOpsgenieServices**](OpsgenieIntegrationAPI.md#ListOpsgenieServices) | **Get** /api/v2/integration/opsgenie/services | Get all service objects
[**UpdateOpsgenieService**](OpsgenieIntegrationAPI.md#UpdateOpsgenieService) | **Patch** /api/v2/integration/opsgenie/services/{integration_service_id} | Update a single service object



## CreateOpsgenieService

> OpsgenieServiceResponse CreateOpsgenieService(ctx).Body(body).Execute()

Create a new service object



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	body := *openapiclient.NewOpsgenieServiceCreateRequest(*openapiclient.NewOpsgenieServiceCreateData(*openapiclient.NewOpsgenieServiceCreateAttributes("fake-opsgenie-service-name", "00000000-0000-0000-0000-000000000000", openapiclient.OpsgenieServiceRegionType("us")), openapiclient.OpsgenieServiceType("opsgenie-service"))) // OpsgenieServiceCreateRequest | Opsgenie service payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OpsgenieIntegrationAPI.CreateOpsgenieService(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpsgenieIntegrationAPI.CreateOpsgenieService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOpsgenieService`: OpsgenieServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `OpsgenieIntegrationAPI.CreateOpsgenieService`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOpsgenieServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**OpsgenieServiceCreateRequest**](OpsgenieServiceCreateRequest.md) | Opsgenie service payload | 

### Return type

[**OpsgenieServiceResponse**](OpsgenieServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteOpsgenieService

> DeleteOpsgenieService(ctx, integrationServiceId).Execute()

Delete a single service object



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	integrationServiceId := "integrationServiceId_example" // string | The UUID of the service.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OpsgenieIntegrationAPI.DeleteOpsgenieService(context.Background(), integrationServiceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpsgenieIntegrationAPI.DeleteOpsgenieService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**integrationServiceId** | **string** | The UUID of the service. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOpsgenieServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOpsgenieService

> OpsgenieServiceResponse GetOpsgenieService(ctx, integrationServiceId).Execute()

Get a single service object



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	integrationServiceId := "integrationServiceId_example" // string | The UUID of the service.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OpsgenieIntegrationAPI.GetOpsgenieService(context.Background(), integrationServiceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpsgenieIntegrationAPI.GetOpsgenieService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOpsgenieService`: OpsgenieServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `OpsgenieIntegrationAPI.GetOpsgenieService`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**integrationServiceId** | **string** | The UUID of the service. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOpsgenieServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OpsgenieServiceResponse**](OpsgenieServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOpsgenieServices

> OpsgenieServicesResponse ListOpsgenieServices(ctx).Execute()

Get all service objects



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OpsgenieIntegrationAPI.ListOpsgenieServices(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpsgenieIntegrationAPI.ListOpsgenieServices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOpsgenieServices`: OpsgenieServicesResponse
	fmt.Fprintf(os.Stdout, "Response from `OpsgenieIntegrationAPI.ListOpsgenieServices`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListOpsgenieServicesRequest struct via the builder pattern


### Return type

[**OpsgenieServicesResponse**](OpsgenieServicesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOpsgenieService

> OpsgenieServiceResponse UpdateOpsgenieService(ctx, integrationServiceId).Body(body).Execute()

Update a single service object



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	integrationServiceId := "integrationServiceId_example" // string | The UUID of the service.
	body := *openapiclient.NewOpsgenieServiceUpdateRequest(*openapiclient.NewOpsgenieServiceUpdateData(*openapiclient.NewOpsgenieServiceUpdateAttributes(), "596da4af-0563-4097-90ff-07230c3f9db3", openapiclient.OpsgenieServiceType("opsgenie-service"))) // OpsgenieServiceUpdateRequest | Opsgenie service payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OpsgenieIntegrationAPI.UpdateOpsgenieService(context.Background(), integrationServiceId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OpsgenieIntegrationAPI.UpdateOpsgenieService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOpsgenieService`: OpsgenieServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `OpsgenieIntegrationAPI.UpdateOpsgenieService`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**integrationServiceId** | **string** | The UUID of the service. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOpsgenieServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**OpsgenieServiceUpdateRequest**](OpsgenieServiceUpdateRequest.md) | Opsgenie service payload. | 

### Return type

[**OpsgenieServiceResponse**](OpsgenieServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

