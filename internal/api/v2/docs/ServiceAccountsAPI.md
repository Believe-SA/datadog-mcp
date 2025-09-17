# \ServiceAccountsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateServiceAccount**](ServiceAccountsAPI.md#CreateServiceAccount) | **Post** /api/v2/service_accounts | Create a service account
[**CreateServiceAccountApplicationKey**](ServiceAccountsAPI.md#CreateServiceAccountApplicationKey) | **Post** /api/v2/service_accounts/{service_account_id}/application_keys | Create an application key for this service account
[**DeleteServiceAccountApplicationKey**](ServiceAccountsAPI.md#DeleteServiceAccountApplicationKey) | **Delete** /api/v2/service_accounts/{service_account_id}/application_keys/{app_key_id} | Delete an application key for this service account
[**GetServiceAccountApplicationKey**](ServiceAccountsAPI.md#GetServiceAccountApplicationKey) | **Get** /api/v2/service_accounts/{service_account_id}/application_keys/{app_key_id} | Get one application key for this service account
[**ListServiceAccountApplicationKeys**](ServiceAccountsAPI.md#ListServiceAccountApplicationKeys) | **Get** /api/v2/service_accounts/{service_account_id}/application_keys | List application keys for this service account
[**UpdateServiceAccountApplicationKey**](ServiceAccountsAPI.md#UpdateServiceAccountApplicationKey) | **Patch** /api/v2/service_accounts/{service_account_id}/application_keys/{app_key_id} | Edit an application key for this service account



## CreateServiceAccount

> UserResponse CreateServiceAccount(ctx).Body(body).Execute()

Create a service account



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
	body := *openapiclient.NewServiceAccountCreateRequest(*openapiclient.NewServiceAccountCreateData(*openapiclient.NewServiceAccountCreateAttributes("jane.doe@example.com", true), openapiclient.UsersType("users"))) // ServiceAccountCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceAccountsAPI.CreateServiceAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.CreateServiceAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateServiceAccount`: UserResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceAccountsAPI.CreateServiceAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateServiceAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ServiceAccountCreateRequest**](ServiceAccountCreateRequest.md) |  | 

### Return type

[**UserResponse**](UserResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateServiceAccountApplicationKey

> ApplicationKeyResponse CreateServiceAccountApplicationKey(ctx, serviceAccountId).Body(body).Execute()

Create an application key for this service account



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
	serviceAccountId := "00000000-0000-1234-0000-000000000000" // string | The ID of the service account.
	body := *openapiclient.NewApplicationKeyCreateRequest(*openapiclient.NewApplicationKeyCreateData(*openapiclient.NewApplicationKeyCreateAttributes("Application Key for managing dashboards"), openapiclient.ApplicationKeysType("application_keys"))) // ApplicationKeyCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceAccountsAPI.CreateServiceAccountApplicationKey(context.Background(), serviceAccountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.CreateServiceAccountApplicationKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateServiceAccountApplicationKey`: ApplicationKeyResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceAccountsAPI.CreateServiceAccountApplicationKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceAccountId** | **string** | The ID of the service account. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateServiceAccountApplicationKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ApplicationKeyCreateRequest**](ApplicationKeyCreateRequest.md) |  | 

### Return type

[**ApplicationKeyResponse**](ApplicationKeyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteServiceAccountApplicationKey

> DeleteServiceAccountApplicationKey(ctx, serviceAccountId, appKeyId).Execute()

Delete an application key for this service account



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
	serviceAccountId := "00000000-0000-1234-0000-000000000000" // string | The ID of the service account.
	appKeyId := "appKeyId_example" // string | The ID of the application key.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ServiceAccountsAPI.DeleteServiceAccountApplicationKey(context.Background(), serviceAccountId, appKeyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.DeleteServiceAccountApplicationKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceAccountId** | **string** | The ID of the service account. | 
**appKeyId** | **string** | The ID of the application key. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteServiceAccountApplicationKeyRequest struct via the builder pattern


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


## GetServiceAccountApplicationKey

> PartialApplicationKeyResponse GetServiceAccountApplicationKey(ctx, serviceAccountId, appKeyId).Execute()

Get one application key for this service account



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
	serviceAccountId := "00000000-0000-1234-0000-000000000000" // string | The ID of the service account.
	appKeyId := "appKeyId_example" // string | The ID of the application key.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceAccountsAPI.GetServiceAccountApplicationKey(context.Background(), serviceAccountId, appKeyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.GetServiceAccountApplicationKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetServiceAccountApplicationKey`: PartialApplicationKeyResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceAccountsAPI.GetServiceAccountApplicationKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceAccountId** | **string** | The ID of the service account. | 
**appKeyId** | **string** | The ID of the application key. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetServiceAccountApplicationKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**PartialApplicationKeyResponse**](PartialApplicationKeyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListServiceAccountApplicationKeys

> ListApplicationKeysResponse ListServiceAccountApplicationKeys(ctx, serviceAccountId).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).Filter(filter).FilterCreatedAtStart(filterCreatedAtStart).FilterCreatedAtEnd(filterCreatedAtEnd).Execute()

List application keys for this service account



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
	serviceAccountId := "00000000-0000-1234-0000-000000000000" // string | The ID of the service account.
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	sort := openapiclient.ApplicationKeysSort("created_at") // ApplicationKeysSort | Application key attribute used to sort results. Sort order is ascending by default. In order to specify a descending sort, prefix the attribute with a minus sign. (optional) (default to "name")
	filter := "filter_example" // string | Filter application keys by the specified string. (optional)
	filterCreatedAtStart := "2020-11-24T18:46:21+00:00" // string | Only include application keys created on or after the specified date. (optional)
	filterCreatedAtEnd := "2020-11-24T18:46:21+00:00" // string | Only include application keys created on or before the specified date. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceAccountsAPI.ListServiceAccountApplicationKeys(context.Background(), serviceAccountId).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).Filter(filter).FilterCreatedAtStart(filterCreatedAtStart).FilterCreatedAtEnd(filterCreatedAtEnd).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.ListServiceAccountApplicationKeys``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListServiceAccountApplicationKeys`: ListApplicationKeysResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceAccountsAPI.ListServiceAccountApplicationKeys`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceAccountId** | **string** | The ID of the service account. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListServiceAccountApplicationKeysRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sort** | [**ApplicationKeysSort**](ApplicationKeysSort.md) | Application key attribute used to sort results. Sort order is ascending by default. In order to specify a descending sort, prefix the attribute with a minus sign. | [default to &quot;name&quot;]
 **filter** | **string** | Filter application keys by the specified string. | 
 **filterCreatedAtStart** | **string** | Only include application keys created on or after the specified date. | 
 **filterCreatedAtEnd** | **string** | Only include application keys created on or before the specified date. | 

### Return type

[**ListApplicationKeysResponse**](ListApplicationKeysResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateServiceAccountApplicationKey

> PartialApplicationKeyResponse UpdateServiceAccountApplicationKey(ctx, serviceAccountId, appKeyId).Body(body).Execute()

Edit an application key for this service account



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
	serviceAccountId := "00000000-0000-1234-0000-000000000000" // string | The ID of the service account.
	appKeyId := "appKeyId_example" // string | The ID of the application key.
	body := *openapiclient.NewApplicationKeyUpdateRequest(*openapiclient.NewApplicationKeyUpdateData(*openapiclient.NewApplicationKeyUpdateAttributes(), "00112233-4455-6677-8899-aabbccddeeff", openapiclient.ApplicationKeysType("application_keys"))) // ApplicationKeyUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceAccountsAPI.UpdateServiceAccountApplicationKey(context.Background(), serviceAccountId, appKeyId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceAccountsAPI.UpdateServiceAccountApplicationKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateServiceAccountApplicationKey`: PartialApplicationKeyResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceAccountsAPI.UpdateServiceAccountApplicationKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**serviceAccountId** | **string** | The ID of the service account. | 
**appKeyId** | **string** | The ID of the application key. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateServiceAccountApplicationKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**ApplicationKeyUpdateRequest**](ApplicationKeyUpdateRequest.md) |  | 

### Return type

[**PartialApplicationKeyResponse**](PartialApplicationKeyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

