# \APIManagementAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOpenAPI**](APIManagementAPI.md#CreateOpenAPI) | **Post** /api/v2/apicatalog/openapi | Create a new API
[**DeleteOpenAPI**](APIManagementAPI.md#DeleteOpenAPI) | **Delete** /api/v2/apicatalog/api/{id} | Delete an API
[**GetOpenAPI**](APIManagementAPI.md#GetOpenAPI) | **Get** /api/v2/apicatalog/api/{id}/openapi | Get an API
[**ListAPIs**](APIManagementAPI.md#ListAPIs) | **Get** /api/v2/apicatalog/api | List APIs
[**UpdateOpenAPI**](APIManagementAPI.md#UpdateOpenAPI) | **Put** /api/v2/apicatalog/api/{id}/openapi | Update an API



## CreateOpenAPI

> CreateOpenAPIResponse CreateOpenAPI(ctx).OpenapiSpecFile(openapiSpecFile).Execute()

Create a new API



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
	openapiSpecFile := os.NewFile(1234, "some_file") // *os.File | Binary `OpenAPI` spec file (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APIManagementAPI.CreateOpenAPI(context.Background()).OpenapiSpecFile(openapiSpecFile).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APIManagementAPI.CreateOpenAPI``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOpenAPI`: CreateOpenAPIResponse
	fmt.Fprintf(os.Stdout, "Response from `APIManagementAPI.CreateOpenAPI`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOpenAPIRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openapiSpecFile** | ***os.File** | Binary &#x60;OpenAPI&#x60; spec file | 

### Return type

[**CreateOpenAPIResponse**](CreateOpenAPIResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteOpenAPI

> DeleteOpenAPI(ctx, id).Execute()

Delete an API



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | ID of the API to delete

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.APIManagementAPI.DeleteOpenAPI(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APIManagementAPI.DeleteOpenAPI``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the API to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOpenAPIRequest struct via the builder pattern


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


## GetOpenAPI

> *os.File GetOpenAPI(ctx, id).Execute()

Get an API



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | ID of the API to retrieve

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APIManagementAPI.GetOpenAPI(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APIManagementAPI.GetOpenAPI``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOpenAPI`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `APIManagementAPI.GetOpenAPI`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the API to retrieve | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOpenAPIRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[***os.File**](*os.File.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: multipart/form-data, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAPIs

> ListAPIsResponse ListAPIs(ctx).Query(query).PageLimit(pageLimit).PageOffset(pageOffset).Execute()

List APIs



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
	query := "payments" // string | Filter APIs by name (optional)
	pageLimit := int64(789) // int64 | Number of items per page. (optional) (default to 20)
	pageOffset := int64(789) // int64 | Offset for pagination. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APIManagementAPI.ListAPIs(context.Background()).Query(query).PageLimit(pageLimit).PageOffset(pageOffset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APIManagementAPI.ListAPIs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAPIs`: ListAPIsResponse
	fmt.Fprintf(os.Stdout, "Response from `APIManagementAPI.ListAPIs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAPIsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **query** | **string** | Filter APIs by name | 
 **pageLimit** | **int64** | Number of items per page. | [default to 20]
 **pageOffset** | **int64** | Offset for pagination. | [default to 0]

### Return type

[**ListAPIsResponse**](ListAPIsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOpenAPI

> UpdateOpenAPIResponse UpdateOpenAPI(ctx, id).OpenapiSpecFile(openapiSpecFile).Execute()

Update an API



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | ID of the API to modify
	openapiSpecFile := os.NewFile(1234, "some_file") // *os.File | Binary `OpenAPI` spec file (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.APIManagementAPI.UpdateOpenAPI(context.Background(), id).OpenapiSpecFile(openapiSpecFile).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `APIManagementAPI.UpdateOpenAPI``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOpenAPI`: UpdateOpenAPIResponse
	fmt.Fprintf(os.Stdout, "Response from `APIManagementAPI.UpdateOpenAPI`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the API to modify | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOpenAPIRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **openapiSpecFile** | ***os.File** | Binary &#x60;OpenAPI&#x60; spec file | 

### Return type

[**UpdateOpenAPIResponse**](UpdateOpenAPIResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

