# \DataDeletionAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelDataDeletionRequest**](DataDeletionAPI.md#CancelDataDeletionRequest) | **Put** /api/v2/deletion/requests/{id}/cancel | Cancels a data deletion request
[**CreateDataDeletionRequest**](DataDeletionAPI.md#CreateDataDeletionRequest) | **Post** /api/v2/deletion/data/{product} | Creates a data deletion request
[**GetDataDeletionRequests**](DataDeletionAPI.md#GetDataDeletionRequests) | **Get** /api/v2/deletion/requests | Gets a list of data deletion requests



## CancelDataDeletionRequest

> CancelDataDeletionResponseBody CancelDataDeletionRequest(ctx, id).Execute()

Cancels a data deletion request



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
	id := "id_example" // string | ID of the deletion request.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataDeletionAPI.CancelDataDeletionRequest(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataDeletionAPI.CancelDataDeletionRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelDataDeletionRequest`: CancelDataDeletionResponseBody
	fmt.Fprintf(os.Stdout, "Response from `DataDeletionAPI.CancelDataDeletionRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the deletion request. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelDataDeletionRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CancelDataDeletionResponseBody**](CancelDataDeletionResponseBody.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDataDeletionRequest

> CreateDataDeletionResponseBody CreateDataDeletionRequest(ctx, product).CreateDataDeletionRequestBody(createDataDeletionRequestBody).Execute()

Creates a data deletion request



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
	product := "product_example" // string | Name of the product to be deleted, either `logs` or `rum`.
	createDataDeletionRequestBody := *openapiclient.NewCreateDataDeletionRequestBody(*openapiclient.NewCreateDataDeletionRequestBodyData(*openapiclient.NewCreateDataDeletionRequestBodyAttributes(int64(1672527600000), map[string]string{"key": "Inner_example"}, int64(1704063600000)), openapiclient.CreateDataDeletionRequestBodyDataType("create_deletion_req"))) // CreateDataDeletionRequestBody | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataDeletionAPI.CreateDataDeletionRequest(context.Background(), product).CreateDataDeletionRequestBody(createDataDeletionRequestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataDeletionAPI.CreateDataDeletionRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDataDeletionRequest`: CreateDataDeletionResponseBody
	fmt.Fprintf(os.Stdout, "Response from `DataDeletionAPI.CreateDataDeletionRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**product** | **string** | Name of the product to be deleted, either &#x60;logs&#x60; or &#x60;rum&#x60;. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateDataDeletionRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **createDataDeletionRequestBody** | [**CreateDataDeletionRequestBody**](CreateDataDeletionRequestBody.md) |  | 

### Return type

[**CreateDataDeletionResponseBody**](CreateDataDeletionResponseBody.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDataDeletionRequests

> GetDataDeletionsResponseBody GetDataDeletionRequests(ctx).NextPage(nextPage).Product(product).Query(query).Status(status).PageSize(pageSize).Execute()

Gets a list of data deletion requests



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
	nextPage := "cGFnZTI=" // string | The next page of the previous search. If the next_page parameter is included, the rest of the query elements are ignored. (optional)
	product := "logs" // string | Retrieve only the requests related to the given product. (optional)
	query := "service:xyz host:abc" // string | Retrieve only the requests that matches the given query. (optional)
	status := "pending" // string | Retrieve only the requests with the given status. (optional)
	pageSize := int64(50) // int64 | Sets the page size of the search. (optional) (default to 50)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DataDeletionAPI.GetDataDeletionRequests(context.Background()).NextPage(nextPage).Product(product).Query(query).Status(status).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DataDeletionAPI.GetDataDeletionRequests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDataDeletionRequests`: GetDataDeletionsResponseBody
	fmt.Fprintf(os.Stdout, "Response from `DataDeletionAPI.GetDataDeletionRequests`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetDataDeletionRequestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **nextPage** | **string** | The next page of the previous search. If the next_page parameter is included, the rest of the query elements are ignored. | 
 **product** | **string** | Retrieve only the requests related to the given product. | 
 **query** | **string** | Retrieve only the requests that matches the given query. | 
 **status** | **string** | Retrieve only the requests with the given status. | 
 **pageSize** | **int64** | Sets the page size of the search. | [default to 50]

### Return type

[**GetDataDeletionsResponseBody**](GetDataDeletionsResponseBody.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

