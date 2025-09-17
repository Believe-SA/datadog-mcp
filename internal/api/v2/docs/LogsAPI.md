# \LogsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AggregateLogs**](LogsAPI.md#AggregateLogs) | **Post** /api/v2/logs/analytics/aggregate | Aggregate events
[**ListLogs**](LogsAPI.md#ListLogs) | **Post** /api/v2/logs/events/search | Search logs (POST)
[**ListLogsGet**](LogsAPI.md#ListLogsGet) | **Get** /api/v2/logs/events | Search logs (GET)
[**SubmitLog**](LogsAPI.md#SubmitLog) | **Post** /api/v2/logs | Send logs



## AggregateLogs

> LogsAggregateResponse AggregateLogs(ctx).Body(body).Execute()

Aggregate events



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
	body := *openapiclient.NewLogsAggregateRequest() // LogsAggregateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsAPI.AggregateLogs(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsAPI.AggregateLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AggregateLogs`: LogsAggregateResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsAPI.AggregateLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAggregateLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**LogsAggregateRequest**](LogsAggregateRequest.md) |  | 

### Return type

[**LogsAggregateResponse**](LogsAggregateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLogs

> LogsListResponse ListLogs(ctx).Body(body).Execute()

Search logs (POST)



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
	body := *openapiclient.NewLogsListRequest() // LogsListRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsAPI.ListLogs(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsAPI.ListLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLogs`: LogsListResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsAPI.ListLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**LogsListRequest**](LogsListRequest.md) |  | 

### Return type

[**LogsListResponse**](LogsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLogsGet

> LogsListResponse ListLogsGet(ctx).FilterQuery(filterQuery).FilterIndexes(filterIndexes).FilterFrom(filterFrom).FilterTo(filterTo).FilterStorageTier(filterStorageTier).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Search logs (GET)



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
	filterQuery := "@datacenter:us @role:db" // string | Search query following logs syntax. (optional)
	filterIndexes := []string{"Inner_example"} // []string | For customers with multiple indexes, the indexes to search. Defaults to '*' which means all indexes (optional)
	filterFrom := time.Now() // time.Time | Minimum timestamp for requested logs. (optional)
	filterTo := time.Now() // time.Time | Maximum timestamp for requested logs. (optional)
	filterStorageTier := openapiclient.LogsStorageTier("indexes") // LogsStorageTier | Specifies the storage type to be used (optional) (default to "indexes")
	sort := openapiclient.LogsSort("timestamp") // LogsSort | Order of logs in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | List following results with a cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | Maximum number of logs in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsAPI.ListLogsGet(context.Background()).FilterQuery(filterQuery).FilterIndexes(filterIndexes).FilterFrom(filterFrom).FilterTo(filterTo).FilterStorageTier(filterStorageTier).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsAPI.ListLogsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLogsGet`: LogsListResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsAPI.ListLogsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListLogsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | Search query following logs syntax. | 
 **filterIndexes** | **[]string** | For customers with multiple indexes, the indexes to search. Defaults to &#39;*&#39; which means all indexes | 
 **filterFrom** | **time.Time** | Minimum timestamp for requested logs. | 
 **filterTo** | **time.Time** | Maximum timestamp for requested logs. | 
 **filterStorageTier** | [**LogsStorageTier**](LogsStorageTier.md) | Specifies the storage type to be used | [default to &quot;indexes&quot;]
 **sort** | [**LogsSort**](LogsSort.md) | Order of logs in results. | 
 **pageCursor** | **string** | List following results with a cursor provided in the previous query. | 
 **pageLimit** | **int32** | Maximum number of logs in the response. | [default to 10]

### Return type

[**LogsListResponse**](LogsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SubmitLog

> map[string]interface{} SubmitLog(ctx).Body(body).ContentEncoding(contentEncoding).Ddtags(ddtags).Execute()

Send logs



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
	body := []openapiclient.HTTPLogItem{*openapiclient.NewHTTPLogItem("2019-11-19T14:37:58,995 INFO [process.name][20081] Hello World")} // []HTTPLogItem | Log to send (JSON format).
	contentEncoding := openapiclient.ContentEncoding("identity") // ContentEncoding | HTTP header used to compress the media-type. (optional)
	ddtags := "env:prod,user:my-user" // string | Log tags can be passed as query parameters with `text/plain` content type. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsAPI.SubmitLog(context.Background()).Body(body).ContentEncoding(contentEncoding).Ddtags(ddtags).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsAPI.SubmitLog``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SubmitLog`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `LogsAPI.SubmitLog`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSubmitLogRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**[]HTTPLogItem**](HTTPLogItem.md) | Log to send (JSON format). | 
 **contentEncoding** | [**ContentEncoding**](ContentEncoding.md) | HTTP header used to compress the media-type. | 
 **ddtags** | **string** | Log tags can be passed as query parameters with &#x60;text/plain&#x60; content type. | 

### Return type

**map[string]interface{}**

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json, application/logplex-1, text/plain
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

