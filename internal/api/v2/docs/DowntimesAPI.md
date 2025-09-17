# \DowntimesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelDowntime**](DowntimesAPI.md#CancelDowntime) | **Delete** /api/v2/downtime/{downtime_id} | Cancel a downtime
[**CreateDowntime**](DowntimesAPI.md#CreateDowntime) | **Post** /api/v2/downtime | Schedule a downtime
[**GetDowntime**](DowntimesAPI.md#GetDowntime) | **Get** /api/v2/downtime/{downtime_id} | Get a downtime
[**ListDowntimes**](DowntimesAPI.md#ListDowntimes) | **Get** /api/v2/downtime | Get all downtimes
[**ListMonitorDowntimes**](DowntimesAPI.md#ListMonitorDowntimes) | **Get** /api/v2/monitor/{monitor_id}/downtime_matches | Get active downtimes for a monitor
[**UpdateDowntime**](DowntimesAPI.md#UpdateDowntime) | **Patch** /api/v2/downtime/{downtime_id} | Update a downtime



## CancelDowntime

> CancelDowntime(ctx, downtimeId).Execute()

Cancel a downtime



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
	downtimeId := "00000000-0000-1234-0000-000000000000" // string | ID of the downtime to cancel.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DowntimesAPI.CancelDowntime(context.Background(), downtimeId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.CancelDowntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**downtimeId** | **string** | ID of the downtime to cancel. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelDowntimeRequest struct via the builder pattern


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


## CreateDowntime

> DowntimeResponse CreateDowntime(ctx).Body(body).Execute()

Schedule a downtime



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
	body := *openapiclient.NewDowntimeCreateRequest(*openapiclient.NewDowntimeCreateRequestData(*openapiclient.NewDowntimeCreateRequestAttributes(openapiclient.DowntimeMonitorIdentifier{DowntimeMonitorIdentifierId: openapiclient.NewDowntimeMonitorIdentifierId(int64(123))}, "env:(staging OR prod) AND datacenter:us-east-1"), openapiclient.DowntimeResourceType("downtime"))) // DowntimeCreateRequest | Schedule a downtime request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DowntimesAPI.CreateDowntime(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.CreateDowntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDowntime`: DowntimeResponse
	fmt.Fprintf(os.Stdout, "Response from `DowntimesAPI.CreateDowntime`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDowntimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DowntimeCreateRequest**](DowntimeCreateRequest.md) | Schedule a downtime request body. | 

### Return type

[**DowntimeResponse**](DowntimeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDowntime

> DowntimeResponse GetDowntime(ctx, downtimeId).Include(include).Execute()

Get a downtime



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
	downtimeId := "00000000-0000-1234-0000-000000000000" // string | ID of the downtime to fetch.
	include := "created_by,monitor" // string | Comma-separated list of resource paths for related resources to include in the response. Supported resource paths are `created_by` and `monitor`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DowntimesAPI.GetDowntime(context.Background(), downtimeId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.GetDowntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDowntime`: DowntimeResponse
	fmt.Fprintf(os.Stdout, "Response from `DowntimesAPI.GetDowntime`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**downtimeId** | **string** | ID of the downtime to fetch. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDowntimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of resource paths for related resources to include in the response. Supported resource paths are &#x60;created_by&#x60; and &#x60;monitor&#x60;. | 

### Return type

[**DowntimeResponse**](DowntimeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDowntimes

> ListDowntimesResponse ListDowntimes(ctx).CurrentOnly(currentOnly).Include(include).PageOffset(pageOffset).PageLimit(pageLimit).Execute()

Get all downtimes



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
	currentOnly := true // bool | Only return downtimes that are active when the request is made. (optional)
	include := "created_by,monitor" // string | Comma-separated list of resource paths for related resources to include in the response. Supported resource paths are `created_by` and `monitor`. (optional)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	pageLimit := int64(100) // int64 | Maximum number of downtimes in the response. (optional) (default to 30)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DowntimesAPI.ListDowntimes(context.Background()).CurrentOnly(currentOnly).Include(include).PageOffset(pageOffset).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.ListDowntimes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDowntimes`: ListDowntimesResponse
	fmt.Fprintf(os.Stdout, "Response from `DowntimesAPI.ListDowntimes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDowntimesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **currentOnly** | **bool** | Only return downtimes that are active when the request is made. | 
 **include** | **string** | Comma-separated list of resource paths for related resources to include in the response. Supported resource paths are &#x60;created_by&#x60; and &#x60;monitor&#x60;. | 
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **pageLimit** | **int64** | Maximum number of downtimes in the response. | [default to 30]

### Return type

[**ListDowntimesResponse**](ListDowntimesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMonitorDowntimes

> MonitorDowntimeMatchResponse ListMonitorDowntimes(ctx, monitorId).PageOffset(pageOffset).PageLimit(pageLimit).Execute()

Get active downtimes for a monitor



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
	monitorId := int64(789) // int64 | The id of the monitor.
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	pageLimit := int64(100) // int64 | Maximum number of downtimes in the response. (optional) (default to 30)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DowntimesAPI.ListMonitorDowntimes(context.Background(), monitorId).PageOffset(pageOffset).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.ListMonitorDowntimes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMonitorDowntimes`: MonitorDowntimeMatchResponse
	fmt.Fprintf(os.Stdout, "Response from `DowntimesAPI.ListMonitorDowntimes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorId** | **int64** | The id of the monitor. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMonitorDowntimesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **pageLimit** | **int64** | Maximum number of downtimes in the response. | [default to 30]

### Return type

[**MonitorDowntimeMatchResponse**](MonitorDowntimeMatchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDowntime

> DowntimeResponse UpdateDowntime(ctx, downtimeId).Body(body).Execute()

Update a downtime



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
	downtimeId := "00e000000-0000-1234-0000-000000000000" // string | ID of the downtime to update.
	body := *openapiclient.NewDowntimeUpdateRequest(*openapiclient.NewDowntimeUpdateRequestData(*openapiclient.NewDowntimeUpdateRequestAttributes(), "00000000-0000-1234-0000-000000000000", openapiclient.DowntimeResourceType("downtime"))) // DowntimeUpdateRequest | Update a downtime request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DowntimesAPI.UpdateDowntime(context.Background(), downtimeId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DowntimesAPI.UpdateDowntime``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDowntime`: DowntimeResponse
	fmt.Fprintf(os.Stdout, "Response from `DowntimesAPI.UpdateDowntime`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**downtimeId** | **string** | ID of the downtime to update. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDowntimeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**DowntimeUpdateRequest**](DowntimeUpdateRequest.md) | Update a downtime request body. | 

### Return type

[**DowntimeResponse**](DowntimeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

