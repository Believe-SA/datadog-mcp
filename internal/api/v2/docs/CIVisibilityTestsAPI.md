# \CIVisibilityTestsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AggregateCIAppTestEvents**](CIVisibilityTestsAPI.md#AggregateCIAppTestEvents) | **Post** /api/v2/ci/tests/analytics/aggregate | Aggregate tests events
[**ListCIAppTestEvents**](CIVisibilityTestsAPI.md#ListCIAppTestEvents) | **Get** /api/v2/ci/tests/events | Get a list of tests events
[**SearchCIAppTestEvents**](CIVisibilityTestsAPI.md#SearchCIAppTestEvents) | **Post** /api/v2/ci/tests/events/search | Search tests events



## AggregateCIAppTestEvents

> CIAppTestsAnalyticsAggregateResponse AggregateCIAppTestEvents(ctx).Body(body).Execute()

Aggregate tests events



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
	body := *openapiclient.NewCIAppTestsAggregateRequest() // CIAppTestsAggregateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityTestsAPI.AggregateCIAppTestEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityTestsAPI.AggregateCIAppTestEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AggregateCIAppTestEvents`: CIAppTestsAnalyticsAggregateResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityTestsAPI.AggregateCIAppTestEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAggregateCIAppTestEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CIAppTestsAggregateRequest**](CIAppTestsAggregateRequest.md) |  | 

### Return type

[**CIAppTestsAnalyticsAggregateResponse**](CIAppTestsAnalyticsAggregateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCIAppTestEvents

> CIAppTestEventsResponse ListCIAppTestEvents(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a list of tests events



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
	filterQuery := "@test.name:test_foo @test.suite:github.com/DataDog/dd-go/model" // string | Search query following log syntax. (optional)
	filterFrom := time.Now() // time.Time | Minimum timestamp for requested events. (optional)
	filterTo := time.Now() // time.Time | Maximum timestamp for requested events. (optional)
	sort := openapiclient.CIAppSort("timestamp") // CIAppSort | Order of events in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | List following results with a cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | Maximum number of events in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityTestsAPI.ListCIAppTestEvents(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityTestsAPI.ListCIAppTestEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCIAppTestEvents`: CIAppTestEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityTestsAPI.ListCIAppTestEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCIAppTestEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | Search query following log syntax. | 
 **filterFrom** | **time.Time** | Minimum timestamp for requested events. | 
 **filterTo** | **time.Time** | Maximum timestamp for requested events. | 
 **sort** | [**CIAppSort**](CIAppSort.md) | Order of events in results. | 
 **pageCursor** | **string** | List following results with a cursor provided in the previous query. | 
 **pageLimit** | **int32** | Maximum number of events in the response. | [default to 10]

### Return type

[**CIAppTestEventsResponse**](CIAppTestEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchCIAppTestEvents

> CIAppTestEventsResponse SearchCIAppTestEvents(ctx).Body(body).Execute()

Search tests events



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
	body := *openapiclient.NewCIAppTestEventsRequest() // CIAppTestEventsRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CIVisibilityTestsAPI.SearchCIAppTestEvents(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityTestsAPI.SearchCIAppTestEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchCIAppTestEvents`: CIAppTestEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `CIVisibilityTestsAPI.SearchCIAppTestEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchCIAppTestEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CIAppTestEventsRequest**](CIAppTestEventsRequest.md) |  | 

### Return type

[**CIAppTestEventsResponse**](CIAppTestEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

