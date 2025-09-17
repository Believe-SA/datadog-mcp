# \ContainerImagesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListContainerImages**](ContainerImagesAPI.md#ListContainerImages) | **Get** /api/v2/container_images | Get all Container Images



## ListContainerImages

> ContainerImagesResponse ListContainerImages(ctx).FilterTags(filterTags).GroupBy(groupBy).Sort(sort).PageSize(pageSize).PageCursor(pageCursor).Execute()

Get all Container Images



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
	filterTags := "short_image:redis,status:running" // string | Comma-separated list of tags to filter Container Images by. (optional)
	groupBy := "registry,image_tags" // string | Comma-separated list of tags to group Container Images by. (optional)
	sort := "container_count" // string | Attribute to sort Container Images by. (optional)
	pageSize := int32(56) // int32 | Maximum number of results returned. (optional) (default to 1000)
	pageCursor := "pageCursor_example" // string | String to query the next page of results. This key is provided with each valid response from the API in `meta.pagination.next_cursor`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ContainerImagesAPI.ListContainerImages(context.Background()).FilterTags(filterTags).GroupBy(groupBy).Sort(sort).PageSize(pageSize).PageCursor(pageCursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ContainerImagesAPI.ListContainerImages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListContainerImages`: ContainerImagesResponse
	fmt.Fprintf(os.Stdout, "Response from `ContainerImagesAPI.ListContainerImages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListContainerImagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterTags** | **string** | Comma-separated list of tags to filter Container Images by. | 
 **groupBy** | **string** | Comma-separated list of tags to group Container Images by. | 
 **sort** | **string** | Attribute to sort Container Images by. | 
 **pageSize** | **int32** | Maximum number of results returned. | [default to 1000]
 **pageCursor** | **string** | String to query the next page of results. This key is provided with each valid response from the API in &#x60;meta.pagination.next_cursor&#x60;. | 

### Return type

[**ContainerImagesResponse**](ContainerImagesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

