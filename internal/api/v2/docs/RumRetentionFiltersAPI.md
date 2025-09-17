# \RumRetentionFiltersAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateRetentionFilter**](RumRetentionFiltersAPI.md#CreateRetentionFilter) | **Post** /api/v2/rum/applications/{app_id}/retention_filters | Create a RUM retention filter
[**DeleteRetentionFilter**](RumRetentionFiltersAPI.md#DeleteRetentionFilter) | **Delete** /api/v2/rum/applications/{app_id}/retention_filters/{rf_id} | Delete a RUM retention filter
[**GetRetentionFilter**](RumRetentionFiltersAPI.md#GetRetentionFilter) | **Get** /api/v2/rum/applications/{app_id}/retention_filters/{rf_id} | Get a RUM retention filter
[**ListRetentionFilters**](RumRetentionFiltersAPI.md#ListRetentionFilters) | **Get** /api/v2/rum/applications/{app_id}/retention_filters | Get all RUM retention filters
[**OrderRetentionFilters**](RumRetentionFiltersAPI.md#OrderRetentionFilters) | **Patch** /api/v2/rum/applications/{app_id}/relationships/retention_filters | Order RUM retention filters
[**UpdateRetentionFilter**](RumRetentionFiltersAPI.md#UpdateRetentionFilter) | **Patch** /api/v2/rum/applications/{app_id}/retention_filters/{rf_id} | Update a RUM retention filter



## CreateRetentionFilter

> RumRetentionFilterResponse CreateRetentionFilter(ctx, appId).Body(body).Execute()

Create a RUM retention filter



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
	appId := "appId_example" // string | RUM application ID.
	body := *openapiclient.NewRumRetentionFilterCreateRequest(*openapiclient.NewRumRetentionFilterCreateData(*openapiclient.NewRumRetentionFilterCreateAttributes(openapiclient.RumRetentionFilterEventType("session"), "Retention filter for session", int64(25)), openapiclient.RumRetentionFilterType("retention_filters"))) // RumRetentionFilterCreateRequest | The definition of the new RUM retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumRetentionFiltersAPI.CreateRetentionFilter(context.Background(), appId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.CreateRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateRetentionFilter`: RumRetentionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `RumRetentionFiltersAPI.CreateRetentionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RumRetentionFilterCreateRequest**](RumRetentionFilterCreateRequest.md) | The definition of the new RUM retention filter. | 

### Return type

[**RumRetentionFilterResponse**](RumRetentionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteRetentionFilter

> DeleteRetentionFilter(ctx, appId, rfId).Execute()

Delete a RUM retention filter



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
	appId := "appId_example" // string | RUM application ID.
	rfId := "rfId_example" // string | Retention filter ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.RumRetentionFiltersAPI.DeleteRetentionFilter(context.Background(), appId, rfId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.DeleteRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 
**rfId** | **string** | Retention filter ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRetentionFilterRequest struct via the builder pattern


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


## GetRetentionFilter

> RumRetentionFilterResponse GetRetentionFilter(ctx, appId, rfId).Execute()

Get a RUM retention filter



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
	appId := "appId_example" // string | RUM application ID.
	rfId := "rfId_example" // string | Retention filter ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumRetentionFiltersAPI.GetRetentionFilter(context.Background(), appId, rfId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.GetRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRetentionFilter`: RumRetentionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `RumRetentionFiltersAPI.GetRetentionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 
**rfId** | **string** | Retention filter ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**RumRetentionFilterResponse**](RumRetentionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListRetentionFilters

> RumRetentionFiltersResponse ListRetentionFilters(ctx, appId).Execute()

Get all RUM retention filters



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
	appId := "appId_example" // string | RUM application ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumRetentionFiltersAPI.ListRetentionFilters(context.Background(), appId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.ListRetentionFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListRetentionFilters`: RumRetentionFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `RumRetentionFiltersAPI.ListRetentionFilters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListRetentionFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RumRetentionFiltersResponse**](RumRetentionFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OrderRetentionFilters

> RumRetentionFiltersOrderResponse OrderRetentionFilters(ctx, appId).Body(body).Execute()

Order RUM retention filters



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
	appId := "appId_example" // string | RUM application ID.
	body := *openapiclient.NewRumRetentionFiltersOrderRequest() // RumRetentionFiltersOrderRequest | New definition of the RUM retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumRetentionFiltersAPI.OrderRetentionFilters(context.Background(), appId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.OrderRetentionFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OrderRetentionFilters`: RumRetentionFiltersOrderResponse
	fmt.Fprintf(os.Stdout, "Response from `RumRetentionFiltersAPI.OrderRetentionFilters`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiOrderRetentionFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RumRetentionFiltersOrderRequest**](RumRetentionFiltersOrderRequest.md) | New definition of the RUM retention filter. | 

### Return type

[**RumRetentionFiltersOrderResponse**](RumRetentionFiltersOrderResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateRetentionFilter

> RumRetentionFilterResponse UpdateRetentionFilter(ctx, appId, rfId).Body(body).Execute()

Update a RUM retention filter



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
	appId := "appId_example" // string | RUM application ID.
	rfId := "rfId_example" // string | Retention filter ID.
	body := *openapiclient.NewRumRetentionFilterUpdateRequest(*openapiclient.NewRumRetentionFilterUpdateData(*openapiclient.NewRumRetentionFilterUpdateAttributes(), "051601eb-54a0-abc0-03f9-cc02efa18892", openapiclient.RumRetentionFilterType("retention_filters"))) // RumRetentionFilterUpdateRequest | New definition of the RUM retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumRetentionFiltersAPI.UpdateRetentionFilter(context.Background(), appId, rfId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumRetentionFiltersAPI.UpdateRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateRetentionFilter`: RumRetentionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `RumRetentionFiltersAPI.UpdateRetentionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | RUM application ID. | 
**rfId** | **string** | Retention filter ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**RumRetentionFilterUpdateRequest**](RumRetentionFilterUpdateRequest.md) | New definition of the RUM retention filter. | 

### Return type

[**RumRetentionFilterResponse**](RumRetentionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

