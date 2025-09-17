# \PowerpackAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreatePowerpack**](PowerpackAPI.md#CreatePowerpack) | **Post** /api/v2/powerpacks | Create a new powerpack
[**DeletePowerpack**](PowerpackAPI.md#DeletePowerpack) | **Delete** /api/v2/powerpacks/{powerpack_id} | Delete a powerpack
[**GetPowerpack**](PowerpackAPI.md#GetPowerpack) | **Get** /api/v2/powerpacks/{powerpack_id} | Get a Powerpack
[**ListPowerpacks**](PowerpackAPI.md#ListPowerpacks) | **Get** /api/v2/powerpacks | Get all powerpacks
[**UpdatePowerpack**](PowerpackAPI.md#UpdatePowerpack) | **Patch** /api/v2/powerpacks/{powerpack_id} | Update a powerpack



## CreatePowerpack

> PowerpackResponse CreatePowerpack(ctx).Body(body).Execute()

Create a new powerpack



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
	body := *openapiclient.NewPowerpack() // Powerpack | Create a powerpack request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PowerpackAPI.CreatePowerpack(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PowerpackAPI.CreatePowerpack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePowerpack`: PowerpackResponse
	fmt.Fprintf(os.Stdout, "Response from `PowerpackAPI.CreatePowerpack`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreatePowerpackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**Powerpack**](Powerpack.md) | Create a powerpack request body. | 

### Return type

[**PowerpackResponse**](PowerpackResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePowerpack

> DeletePowerpack(ctx, powerpackId).Execute()

Delete a powerpack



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
	powerpackId := "powerpackId_example" // string | Powerpack id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PowerpackAPI.DeletePowerpack(context.Background(), powerpackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PowerpackAPI.DeletePowerpack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**powerpackId** | **string** | Powerpack id | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePowerpackRequest struct via the builder pattern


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


## GetPowerpack

> PowerpackResponse GetPowerpack(ctx, powerpackId).Execute()

Get a Powerpack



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
	powerpackId := "powerpackId_example" // string | ID of the powerpack.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PowerpackAPI.GetPowerpack(context.Background(), powerpackId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PowerpackAPI.GetPowerpack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPowerpack`: PowerpackResponse
	fmt.Fprintf(os.Stdout, "Response from `PowerpackAPI.GetPowerpack`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**powerpackId** | **string** | ID of the powerpack. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPowerpackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PowerpackResponse**](PowerpackResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListPowerpacks

> ListPowerpacksResponse ListPowerpacks(ctx).PageLimit(pageLimit).PageOffset(pageOffset).Execute()

Get all powerpacks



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
	pageLimit := int64(25) // int64 | Maximum number of powerpacks in the response. (optional) (default to 25)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PowerpackAPI.ListPowerpacks(context.Background()).PageLimit(pageLimit).PageOffset(pageOffset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PowerpackAPI.ListPowerpacks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListPowerpacks`: ListPowerpacksResponse
	fmt.Fprintf(os.Stdout, "Response from `PowerpackAPI.ListPowerpacks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListPowerpacksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLimit** | **int64** | Maximum number of powerpacks in the response. | [default to 25]
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]

### Return type

[**ListPowerpacksResponse**](ListPowerpacksResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdatePowerpack

> PowerpackResponse UpdatePowerpack(ctx, powerpackId).Body(body).Execute()

Update a powerpack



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
	powerpackId := "powerpackId_example" // string | ID of the powerpack.
	body := *openapiclient.NewPowerpack() // Powerpack | Update a powerpack request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PowerpackAPI.UpdatePowerpack(context.Background(), powerpackId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PowerpackAPI.UpdatePowerpack``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdatePowerpack`: PowerpackResponse
	fmt.Fprintf(os.Stdout, "Response from `PowerpackAPI.UpdatePowerpack`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**powerpackId** | **string** | ID of the powerpack. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdatePowerpackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**Powerpack**](Powerpack.md) | Update a powerpack request body. | 

### Return type

[**PowerpackResponse**](PowerpackResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

