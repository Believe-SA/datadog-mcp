# \APMRetentionFiltersAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateApmRetentionFilter**](APMRetentionFiltersAPI.md#CreateApmRetentionFilter) | **Post** /api/v2/apm/config/retention-filters | Create a retention filter
[**DeleteApmRetentionFilter**](APMRetentionFiltersAPI.md#DeleteApmRetentionFilter) | **Delete** /api/v2/apm/config/retention-filters/{filter_id} | Delete a retention filter
[**GetApmRetentionFilter**](APMRetentionFiltersAPI.md#GetApmRetentionFilter) | **Get** /api/v2/apm/config/retention-filters/{filter_id} | Get a given APM retention filter
[**ListApmRetentionFilters**](APMRetentionFiltersAPI.md#ListApmRetentionFilters) | **Get** /api/v2/apm/config/retention-filters | List all APM retention filters
[**ReorderApmRetentionFilters**](APMRetentionFiltersAPI.md#ReorderApmRetentionFilters) | **Put** /api/v2/apm/config/retention-filters-execution-order | Re-order retention filters
[**UpdateApmRetentionFilter**](APMRetentionFiltersAPI.md#UpdateApmRetentionFilter) | **Put** /api/v2/apm/config/retention-filters/{filter_id} | Update a retention filter



## CreateApmRetentionFilter

> RetentionFilterCreateResponse CreateApmRetentionFilter(ctx).Body(body).Execute()

Create a retention filter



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
	body := *openapiclient.NewRetentionFilterCreateRequest(*openapiclient.NewRetentionFilterCreateData(*openapiclient.NewRetentionFilterCreateAttributes(true, *openapiclient.NewSpansFilterCreate("@http.status_code:200 service:my-service"), openapiclient.RetentionFilterType("spans-sampling-processor"), "my retention filter", float64(1.0)), openapiclient.ApmRetentionFilterType("apm_retention_filter"))) // RetentionFilterCreateRequest | The definition of the new retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APMRetentionFiltersAPI.CreateApmRetentionFilter(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.CreateApmRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateApmRetentionFilter`: RetentionFilterCreateResponse
	fmt.Fprintf(os.Stdout, "Response from `APMRetentionFiltersAPI.CreateApmRetentionFilter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateApmRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RetentionFilterCreateRequest**](RetentionFilterCreateRequest.md) | The definition of the new retention filter. | 

### Return type

[**RetentionFilterCreateResponse**](RetentionFilterCreateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteApmRetentionFilter

> DeleteApmRetentionFilter(ctx, filterId).Execute()

Delete a retention filter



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
	filterId := "filterId_example" // string | The ID of the retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.APMRetentionFiltersAPI.DeleteApmRetentionFilter(context.Background(), filterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.DeleteApmRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**filterId** | **string** | The ID of the retention filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteApmRetentionFilterRequest struct via the builder pattern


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


## GetApmRetentionFilter

> RetentionFilterResponse GetApmRetentionFilter(ctx, filterId).Execute()

Get a given APM retention filter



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
	filterId := "filterId_example" // string | The ID of the retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APMRetentionFiltersAPI.GetApmRetentionFilter(context.Background(), filterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.GetApmRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApmRetentionFilter`: RetentionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `APMRetentionFiltersAPI.GetApmRetentionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**filterId** | **string** | The ID of the retention filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApmRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RetentionFilterResponse**](RetentionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApmRetentionFilters

> RetentionFiltersResponse ListApmRetentionFilters(ctx).Execute()

List all APM retention filters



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
	resp, r, err := apiClient.APMRetentionFiltersAPI.ListApmRetentionFilters(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.ListApmRetentionFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApmRetentionFilters`: RetentionFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `APMRetentionFiltersAPI.ListApmRetentionFilters`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListApmRetentionFiltersRequest struct via the builder pattern


### Return type

[**RetentionFiltersResponse**](RetentionFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReorderApmRetentionFilters

> ReorderApmRetentionFilters(ctx).Body(body).Execute()

Re-order retention filters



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
	body := *openapiclient.NewReorderRetentionFiltersRequest([]openapiclient.RetentionFilterWithoutAttributes{*openapiclient.NewRetentionFilterWithoutAttributes("7RBOb7dLSYWI01yc3pIH8w", openapiclient.ApmRetentionFilterType("apm_retention_filter"))}) // ReorderRetentionFiltersRequest | The list of retention filters in the new order.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.APMRetentionFiltersAPI.ReorderApmRetentionFilters(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.ReorderApmRetentionFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReorderApmRetentionFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ReorderRetentionFiltersRequest**](ReorderRetentionFiltersRequest.md) | The list of retention filters in the new order. | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateApmRetentionFilter

> RetentionFilterResponse UpdateApmRetentionFilter(ctx, filterId).Body(body).Execute()

Update a retention filter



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
	filterId := "filterId_example" // string | The ID of the retention filter.
	body := *openapiclient.NewRetentionFilterUpdateRequest(*openapiclient.NewRetentionFilterUpdateData(*openapiclient.NewRetentionFilterUpdateAttributes(true, *openapiclient.NewSpansFilterCreate("@http.status_code:200 service:my-service"), openapiclient.RetentionFilterAllType("spans-sampling-processor"), "my retention filter", float64(1.0)), "retention-filter-id", openapiclient.ApmRetentionFilterType("apm_retention_filter"))) // RetentionFilterUpdateRequest | The updated definition of the retention filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APMRetentionFiltersAPI.UpdateApmRetentionFilter(context.Background(), filterId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APMRetentionFiltersAPI.UpdateApmRetentionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateApmRetentionFilter`: RetentionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `APMRetentionFiltersAPI.UpdateApmRetentionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**filterId** | **string** | The ID of the retention filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateApmRetentionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RetentionFilterUpdateRequest**](RetentionFilterUpdateRequest.md) | The updated definition of the retention filter. | 

### Return type

[**RetentionFilterResponse**](RetentionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

