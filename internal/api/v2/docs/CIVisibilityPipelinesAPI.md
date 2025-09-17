# \CIVisibilityPipelinesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AggregateCIAppPipelineEvents**](CIVisibilityPipelinesAPI.md#AggregateCIAppPipelineEvents) | **Post** /api/v2/ci/pipelines/analytics/aggregate | Aggregate pipelines events
[**CreateCIAppPipelineEvent**](CIVisibilityPipelinesAPI.md#CreateCIAppPipelineEvent) | **Post** /api/v2/ci/pipeline | Send pipeline event
[**ListCIAppPipelineEvents**](CIVisibilityPipelinesAPI.md#ListCIAppPipelineEvents) | **Get** /api/v2/ci/pipelines/events | Get a list of pipelines events
[**SearchCIAppPipelineEvents**](CIVisibilityPipelinesAPI.md#SearchCIAppPipelineEvents) | **Post** /api/v2/ci/pipelines/events/search | Search pipelines events



## AggregateCIAppPipelineEvents

> CIAppPipelinesAnalyticsAggregateResponse AggregateCIAppPipelineEvents(ctx).Body(body).Execute()

Aggregate pipelines events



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
	body := *openapiclient.NewCIAppPipelinesAggregateRequest() // CIAppPipelinesAggregateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityPipelinesAPI.AggregateCIAppPipelineEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityPipelinesAPI.AggregateCIAppPipelineEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AggregateCIAppPipelineEvents`: CIAppPipelinesAnalyticsAggregateResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityPipelinesAPI.AggregateCIAppPipelineEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAggregateCIAppPipelineEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CIAppPipelinesAggregateRequest**](CIAppPipelinesAggregateRequest.md) |  | 

### Return type

[**CIAppPipelinesAnalyticsAggregateResponse**](CIAppPipelinesAnalyticsAggregateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCIAppPipelineEvent

> map[string]interface{} CreateCIAppPipelineEvent(ctx).Body(body).Execute()

Send pipeline event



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
	body := *openapiclient.NewCIAppCreatePipelineEventRequest() // CIAppCreatePipelineEventRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityPipelinesAPI.CreateCIAppPipelineEvent(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityPipelinesAPI.CreateCIAppPipelineEvent``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCIAppPipelineEvent`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityPipelinesAPI.CreateCIAppPipelineEvent`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCIAppPipelineEventRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CIAppCreatePipelineEventRequest**](CIAppCreatePipelineEventRequest.md) |  | 

### Return type

**map[string]interface{}**

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCIAppPipelineEvents

> CIAppPipelineEventsResponse ListCIAppPipelineEvents(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a list of pipelines events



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
	filterQuery := "@ci.provider.name:github @ci.pipeline.name:Pull Request Labeler" // string | Search query following log syntax. (optional)
	filterFrom := time.Now() // time.Time | Minimum timestamp for requested events. (optional)
	filterTo := time.Now() // time.Time | Maximum timestamp for requested events. (optional)
	sort := openapiclient.CIAppSort("timestamp") // CIAppSort | Order of events in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | List following results with a cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | Maximum number of events in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityPipelinesAPI.ListCIAppPipelineEvents(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityPipelinesAPI.ListCIAppPipelineEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCIAppPipelineEvents`: CIAppPipelineEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityPipelinesAPI.ListCIAppPipelineEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCIAppPipelineEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | Search query following log syntax. | 
 **filterFrom** | **time.Time** | Minimum timestamp for requested events. | 
 **filterTo** | **time.Time** | Maximum timestamp for requested events. | 
 **sort** | [**CIAppSort**](CIAppSort.md) | Order of events in results. | 
 **pageCursor** | **string** | List following results with a cursor provided in the previous query. | 
 **pageLimit** | **int32** | Maximum number of events in the response. | [default to 10]

### Return type

[**CIAppPipelineEventsResponse**](CIAppPipelineEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchCIAppPipelineEvents

> CIAppPipelineEventsResponse SearchCIAppPipelineEvents(ctx).Body(body).Execute()

Search pipelines events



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
	body := *openapiclient.NewCIAppPipelineEventsRequest() // CIAppPipelineEventsRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityPipelinesAPI.SearchCIAppPipelineEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityPipelinesAPI.SearchCIAppPipelineEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchCIAppPipelineEvents`: CIAppPipelineEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityPipelinesAPI.SearchCIAppPipelineEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchCIAppPipelineEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CIAppPipelineEventsRequest**](CIAppPipelineEventsRequest.md) |  | 

### Return type

[**CIAppPipelineEventsResponse**](CIAppPipelineEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

