# \AuditAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListAuditLogs**](AuditAPI.md#ListAuditLogs) | **Get** /api/v2/audit/events | Get a list of Audit Logs events
[**SearchAuditLogs**](AuditAPI.md#SearchAuditLogs) | **Post** /api/v2/audit/events/search | Search Audit Logs events



## ListAuditLogs

> AuditLogsEventsResponse ListAuditLogs(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a list of Audit Logs events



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
	filterQuery := "@type:session @application_id:xxxx" // string | Search query following Audit Logs syntax. (optional)
	filterFrom := time.Now() // time.Time | Minimum timestamp for requested events. (optional)
	filterTo := time.Now() // time.Time | Maximum timestamp for requested events. (optional)
	sort := openapiclient.AuditLogsSort("timestamp") // AuditLogsSort | Order of events in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | List following results with a cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | Maximum number of events in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuditAPI.ListAuditLogs(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.ListAuditLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAuditLogs`: AuditLogsEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `AuditAPI.ListAuditLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAuditLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | Search query following Audit Logs syntax. | 
 **filterFrom** | **time.Time** | Minimum timestamp for requested events. | 
 **filterTo** | **time.Time** | Maximum timestamp for requested events. | 
 **sort** | [**AuditLogsSort**](AuditLogsSort.md) | Order of events in results. | 
 **pageCursor** | **string** | List following results with a cursor provided in the previous query. | 
 **pageLimit** | **int32** | Maximum number of events in the response. | [default to 10]

### Return type

[**AuditLogsEventsResponse**](AuditLogsEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchAuditLogs

> AuditLogsEventsResponse SearchAuditLogs(ctx).Body(body).Execute()

Search Audit Logs events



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
	body := *openapiclient.NewAuditLogsSearchEventsRequest() // AuditLogsSearchEventsRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuditAPI.SearchAuditLogs(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.SearchAuditLogs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchAuditLogs`: AuditLogsEventsResponse
	fmt.Fprintf(os.Stdout, "Response from `AuditAPI.SearchAuditLogs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchAuditLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AuditLogsSearchEventsRequest**](AuditLogsSearchEventsRequest.md) |  | 

### Return type

[**AuditLogsEventsResponse**](AuditLogsEventsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

