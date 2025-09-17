# \ContainersAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListContainers**](ContainersAPI.md#ListContainers) | **Get** /api/v2/containers | Get All Containers



## ListContainers

> ContainersResponse ListContainers(ctx).FilterTags(filterTags).GroupBy(groupBy).Sort(sort).PageSize(pageSize).PageCursor(pageCursor).Execute()

Get All Containers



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
	filterTags := "env:prod,short_image:cassandra" // string | Comma-separated list of tags to filter containers by. (optional)
	groupBy := "datacenter,cluster" // string | Comma-separated list of tags to group containers by. (optional)
	sort := "started_at" // string | Attribute to sort containers by. (optional)
	pageSize := int32(56) // int32 | Maximum number of results returned. (optional) (default to 1000)
	pageCursor := "pageCursor_example" // string | String to query the next page of results. This key is provided with each valid response from the API in `meta.pagination.next_cursor`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContainersAPI.ListContainers(context.Background()).FilterTags(filterTags).GroupBy(groupBy).Sort(sort).PageSize(pageSize).PageCursor(pageCursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContainersAPI.ListContainers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListContainers`: ContainersResponse
	fmt.Fprintf(os.Stdout, "Response from `ContainersAPI.ListContainers`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListContainersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterTags** | **string** | Comma-separated list of tags to filter containers by. | 
 **groupBy** | **string** | Comma-separated list of tags to group containers by. | 
 **sort** | **string** | Attribute to sort containers by. | 
 **pageSize** | **int32** | Maximum number of results returned. | [default to 1000]
 **pageCursor** | **string** | String to query the next page of results. This key is provided with each valid response from the API in &#x60;meta.pagination.next_cursor&#x60;. | 

### Return type

[**ContainersResponse**](ContainersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

