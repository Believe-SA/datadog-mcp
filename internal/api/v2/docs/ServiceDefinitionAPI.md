# \ServiceDefinitionAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOrUpdateServiceDefinitions**](ServiceDefinitionAPI.md#CreateOrUpdateServiceDefinitions) | **Post** /api/v2/services/definitions | Create or update service definition
[**DeleteServiceDefinition**](ServiceDefinitionAPI.md#DeleteServiceDefinition) | **Delete** /api/v2/services/definitions/{service_name} | Delete a single service definition
[**GetServiceDefinition**](ServiceDefinitionAPI.md#GetServiceDefinition) | **Get** /api/v2/services/definitions/{service_name} | Get a single service definition
[**ListServiceDefinitions**](ServiceDefinitionAPI.md#ListServiceDefinitions) | **Get** /api/v2/services/definitions | Get all service definitions



## CreateOrUpdateServiceDefinitions

> ServiceDefinitionCreateResponse CreateOrUpdateServiceDefinitions(ctx).Body(body).Execute()

Create or update service definition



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
	body := openapiclient.ServiceDefinitionsCreateRequest{ServiceDefinitionV2: openapiclient.NewServiceDefinitionV2("my-service", openapiclient.ServiceDefinitionV2Version("v2"))} // ServiceDefinitionsCreateRequest | Service Definition YAML/JSON.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceDefinitionAPI.CreateOrUpdateServiceDefinitions(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceDefinitionAPI.CreateOrUpdateServiceDefinitions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOrUpdateServiceDefinitions`: ServiceDefinitionCreateResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceDefinitionAPI.CreateOrUpdateServiceDefinitions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOrUpdateServiceDefinitionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ServiceDefinitionsCreateRequest**](ServiceDefinitionsCreateRequest.md) | Service Definition YAML/JSON. | 

### Return type

[**ServiceDefinitionCreateResponse**](ServiceDefinitionCreateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteServiceDefinition

> DeleteServiceDefinition(ctx, serviceName).Execute()

Delete a single service definition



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
	serviceName := "my-service" // string | The name of the service.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ServiceDefinitionAPI.DeleteServiceDefinition(context.Background(), serviceName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceDefinitionAPI.DeleteServiceDefinition``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceName** | **string** | The name of the service. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteServiceDefinitionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetServiceDefinition

> ServiceDefinitionGetResponse GetServiceDefinition(ctx, serviceName).SchemaVersion(schemaVersion).Execute()

Get a single service definition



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
	serviceName := "my-service" // string | The name of the service.
	schemaVersion := openapiclient.ServiceDefinitionSchemaVersions("v1") // ServiceDefinitionSchemaVersions | The schema version desired in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceDefinitionAPI.GetServiceDefinition(context.Background(), serviceName).SchemaVersion(schemaVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceDefinitionAPI.GetServiceDefinition``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetServiceDefinition`: ServiceDefinitionGetResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceDefinitionAPI.GetServiceDefinition`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceName** | **string** | The name of the service. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetServiceDefinitionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **schemaVersion** | [**ServiceDefinitionSchemaVersions**](ServiceDefinitionSchemaVersions.md) | The schema version desired in the response. | 

### Return type

[**ServiceDefinitionGetResponse**](ServiceDefinitionGetResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListServiceDefinitions

> ServiceDefinitionsListResponse ListServiceDefinitions(ctx).PageSize(pageSize).PageNumber(pageNumber).SchemaVersion(schemaVersion).Execute()

Get all service definitions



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
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	schemaVersion := openapiclient.ServiceDefinitionSchemaVersions("v1") // ServiceDefinitionSchemaVersions | The schema version desired in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceDefinitionAPI.ListServiceDefinitions(context.Background()).PageSize(pageSize).PageNumber(pageNumber).SchemaVersion(schemaVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceDefinitionAPI.ListServiceDefinitions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListServiceDefinitions`: ServiceDefinitionsListResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceDefinitionAPI.ListServiceDefinitions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListServiceDefinitionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **schemaVersion** | [**ServiceDefinitionSchemaVersions**](ServiceDefinitionSchemaVersions.md) | The schema version desired in the response. | 

### Return type

[**ServiceDefinitionsListResponse**](ServiceDefinitionsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

