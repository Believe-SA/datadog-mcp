# \AuthNMappingsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateAuthNMapping**](AuthNMappingsAPI.md#CreateAuthNMapping) | **Post** /api/v2/authn_mappings | Create an AuthN Mapping
[**DeleteAuthNMapping**](AuthNMappingsAPI.md#DeleteAuthNMapping) | **Delete** /api/v2/authn_mappings/{authn_mapping_id} | Delete an AuthN Mapping
[**GetAuthNMapping**](AuthNMappingsAPI.md#GetAuthNMapping) | **Get** /api/v2/authn_mappings/{authn_mapping_id} | Get an AuthN Mapping by UUID
[**ListAuthNMappings**](AuthNMappingsAPI.md#ListAuthNMappings) | **Get** /api/v2/authn_mappings | List all AuthN Mappings
[**UpdateAuthNMapping**](AuthNMappingsAPI.md#UpdateAuthNMapping) | **Patch** /api/v2/authn_mappings/{authn_mapping_id} | Edit an AuthN Mapping



## CreateAuthNMapping

> AuthNMappingResponse CreateAuthNMapping(ctx).Body(body).Execute()

Create an AuthN Mapping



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
	body := *openapiclient.NewAuthNMappingCreateRequest(*openapiclient.NewAuthNMappingCreateData(openapiclient.AuthNMappingsType("authn_mappings"))) // AuthNMappingCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuthNMappingsAPI.CreateAuthNMapping(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuthNMappingsAPI.CreateAuthNMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAuthNMapping`: AuthNMappingResponse
	fmt.Fprintf(os.Stdout, "Response from `AuthNMappingsAPI.CreateAuthNMapping`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAuthNMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AuthNMappingCreateRequest**](AuthNMappingCreateRequest.md) |  | 

### Return type

[**AuthNMappingResponse**](AuthNMappingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAuthNMapping

> DeleteAuthNMapping(ctx, authnMappingId).Execute()

Delete an AuthN Mapping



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
	authnMappingId := "authnMappingId_example" // string | The UUID of the AuthN Mapping.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AuthNMappingsAPI.DeleteAuthNMapping(context.Background(), authnMappingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuthNMappingsAPI.DeleteAuthNMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**authnMappingId** | **string** | The UUID of the AuthN Mapping. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAuthNMappingRequest struct via the builder pattern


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


## GetAuthNMapping

> AuthNMappingResponse GetAuthNMapping(ctx, authnMappingId).Execute()

Get an AuthN Mapping by UUID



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
	authnMappingId := "authnMappingId_example" // string | The UUID of the AuthN Mapping.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuthNMappingsAPI.GetAuthNMapping(context.Background(), authnMappingId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuthNMappingsAPI.GetAuthNMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAuthNMapping`: AuthNMappingResponse
	fmt.Fprintf(os.Stdout, "Response from `AuthNMappingsAPI.GetAuthNMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**authnMappingId** | **string** | The UUID of the AuthN Mapping. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAuthNMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AuthNMappingResponse**](AuthNMappingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAuthNMappings

> AuthNMappingsResponse ListAuthNMappings(ctx).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).Filter(filter).ResourceType(resourceType).Execute()

List all AuthN Mappings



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
	sort := openapiclient.AuthNMappingsSort("created_at") // AuthNMappingsSort | Sort AuthN Mappings depending on the given field. (optional)
	filter := "filter_example" // string | Filter all mappings by the given string. (optional)
	resourceType := openapiclient.AuthNMappingResourceType("role") // AuthNMappingResourceType | Filter by mapping resource type. Defaults to \"role\" if not specified. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuthNMappingsAPI.ListAuthNMappings(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).Filter(filter).ResourceType(resourceType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuthNMappingsAPI.ListAuthNMappings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAuthNMappings`: AuthNMappingsResponse
	fmt.Fprintf(os.Stdout, "Response from `AuthNMappingsAPI.ListAuthNMappings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAuthNMappingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sort** | [**AuthNMappingsSort**](AuthNMappingsSort.md) | Sort AuthN Mappings depending on the given field. | 
 **filter** | **string** | Filter all mappings by the given string. | 
 **resourceType** | [**AuthNMappingResourceType**](AuthNMappingResourceType.md) | Filter by mapping resource type. Defaults to \&quot;role\&quot; if not specified. | 

### Return type

[**AuthNMappingsResponse**](AuthNMappingsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAuthNMapping

> AuthNMappingResponse UpdateAuthNMapping(ctx, authnMappingId).Body(body).Execute()

Edit an AuthN Mapping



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
	authnMappingId := "authnMappingId_example" // string | The UUID of the AuthN Mapping.
	body := *openapiclient.NewAuthNMappingUpdateRequest(*openapiclient.NewAuthNMappingUpdateData("3653d3c6-0c75-11ea-ad28-fb5701eabc7d", openapiclient.AuthNMappingsType("authn_mappings"))) // AuthNMappingUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuthNMappingsAPI.UpdateAuthNMapping(context.Background(), authnMappingId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuthNMappingsAPI.UpdateAuthNMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAuthNMapping`: AuthNMappingResponse
	fmt.Fprintf(os.Stdout, "Response from `AuthNMappingsAPI.UpdateAuthNMapping`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**authnMappingId** | **string** | The UUID of the AuthN Mapping. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAuthNMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**AuthNMappingUpdateRequest**](AuthNMappingUpdateRequest.md) |  | 

### Return type

[**AuthNMappingResponse**](AuthNMappingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

