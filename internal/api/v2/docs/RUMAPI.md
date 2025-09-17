# \RUMAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AggregateRUMEvents**](RUMAPI.md#AggregateRUMEvents) | **Post** /api/v2/rum/analytics/aggregate | Aggregate RUM events
[**CreateRUMApplication**](RUMAPI.md#CreateRUMApplication) | **Post** /api/v2/rum/applications | Create a new RUM application
[**DeleteRUMApplication**](RUMAPI.md#DeleteRUMApplication) | **Delete** /api/v2/rum/applications/{id} | Delete a RUM application
[**GetRUMApplication**](RUMAPI.md#GetRUMApplication) | **Get** /api/v2/rum/applications/{id} | Get a RUM application
[**GetRUMApplications**](RUMAPI.md#GetRUMApplications) | **Get** /api/v2/rum/applications | List all the RUM applications
[**ListRUMEvents**](RUMAPI.md#ListRUMEvents) | **Get** /api/v2/rum/events | Get a list of RUM events
[**SearchRUMEvents**](RUMAPI.md#SearchRUMEvents) | **Post** /api/v2/rum/events/search | Search RUM events
[**UpdateRUMApplication**](RUMAPI.md#UpdateRUMApplication) | **Patch** /api/v2/rum/applications/{id} | Update a RUM application



## AggregateRUMEvents

> RUMAnalyticsAggregateResponse AggregateRUMEvents(ctx).Body(body).Execute()

Aggregate RUM events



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
	body := *openapiclient.NewRUMAggregateRequest() // RUMAggregateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.AggregateRUMEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.AggregateRUMEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AggregateRUMEvents`: RUMAnalyticsAggregateResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.AggregateRUMEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAggregateRUMEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RUMAggregateRequest**](RUMAggregateRequest.md) |  | 

### Return type

[**RUMAnalyticsAggregateResponse**](RUMAnalyticsAggregateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateRUMApplication

> RUMApplicationResponse CreateRUMApplication(ctx).Body(body).Execute()

Create a new RUM application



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
	body := *openapiclient.NewRUMApplicationCreateRequest(*openapiclient.NewRUMApplicationCreate(*openapiclient.NewRUMApplicationCreateAttributes("my_new_rum_application"), openapiclient.RUMApplicationCreateType("rum_application_create"))) // RUMApplicationCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.CreateRUMApplication(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.CreateRUMApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateRUMApplication`: RUMApplicationResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.CreateRUMApplication`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateRUMApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RUMApplicationCreateRequest**](RUMApplicationCreateRequest.md) |  | 

### Return type

[**RUMApplicationResponse**](RUMApplicationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteRUMApplication

> DeleteRUMApplication(ctx, id).Execute()

Delete a RUM application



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
	id := "id_example" // string | RUM application ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.RUMAPI.DeleteRUMApplication(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.DeleteRUMApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRUMApplicationRequest struct via the builder pattern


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


## GetRUMApplication

> RUMApplicationResponse GetRUMApplication(ctx, id).Execute()

Get a RUM application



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
	id := "id_example" // string | RUM application ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.GetRUMApplication(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.GetRUMApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRUMApplication`: RUMApplicationResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.GetRUMApplication`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRUMApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RUMApplicationResponse**](RUMApplicationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRUMApplications

> RUMApplicationsResponse GetRUMApplications(ctx).Execute()

List all the RUM applications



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
	resp, r, err := apiClient.RUMAPI.GetRUMApplications(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.GetRUMApplications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRUMApplications`: RUMApplicationsResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.GetRUMApplications`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetRUMApplicationsRequest struct via the builder pattern


### Return type

[**RUMApplicationsResponse**](RUMApplicationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListRUMEvents

> RUMEventsResponse ListRUMEvents(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a list of RUM events



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	filterQuery := "@type:session @application_id:xxxx" // string | Search query following RUM syntax. (optional)
	filterFrom := time.Now() // time.Time | Minimum timestamp for requested events. (optional)
	filterTo := time.Now() // time.Time | Maximum timestamp for requested events. (optional)
	sort := openapiclient.RUMSort("timestamp") // RUMSort | Order of events in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | List following results with a cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | Maximum number of events in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.ListRUMEvents(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.ListRUMEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListRUMEvents`: RUMEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.ListRUMEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListRUMEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | Search query following RUM syntax. | 
 **filterFrom** | **time.Time** | Minimum timestamp for requested events. | 
 **filterTo** | **time.Time** | Maximum timestamp for requested events. | 
 **sort** | [**RUMSort**](RUMSort.md) | Order of events in results. | 
 **pageCursor** | **string** | List following results with a cursor provided in the previous query. | 
 **pageLimit** | **int32** | Maximum number of events in the response. | [default to 10]

### Return type

[**RUMEventsResponse**](RUMEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchRUMEvents

> RUMEventsResponse SearchRUMEvents(ctx).Body(body).Execute()

Search RUM events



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
	body := *openapiclient.NewRUMSearchEventsRequest() // RUMSearchEventsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.SearchRUMEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.SearchRUMEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchRUMEvents`: RUMEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.SearchRUMEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchRUMEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RUMSearchEventsRequest**](RUMSearchEventsRequest.md) |  | 

### Return type

[**RUMEventsResponse**](RUMEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateRUMApplication

> RUMApplicationResponse UpdateRUMApplication(ctx, id).Body(body).Execute()

Update a RUM application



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
	id := "id_example" // string | RUM application ID.
	body := *openapiclient.NewRUMApplicationUpdateRequest(*openapiclient.NewRUMApplicationUpdate("abcd1234-0000-0000-abcd-1234abcd5678", openapiclient.RUMApplicationUpdateType("rum_application_update"))) // RUMApplicationUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RUMAPI.UpdateRUMApplication(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMAPI.UpdateRUMApplication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateRUMApplication`: RUMApplicationResponse
	fmt.Fprintf(os.Stdout, "Response from `RUMAPI.UpdateRUMApplication`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | RUM application ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateRUMApplicationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RUMApplicationUpdateRequest**](RUMApplicationUpdateRequest.md) |  | 

### Return type

[**RUMApplicationResponse**](RUMApplicationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

