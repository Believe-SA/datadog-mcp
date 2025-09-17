# \LogsCustomDestinationsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateLogsCustomDestination**](LogsCustomDestinationsAPI.md#CreateLogsCustomDestination) | **Post** /api/v2/logs/config/custom-destinations | Create a custom destination
[**DeleteLogsCustomDestination**](LogsCustomDestinationsAPI.md#DeleteLogsCustomDestination) | **Delete** /api/v2/logs/config/custom-destinations/{custom_destination_id} | Delete a custom destination
[**GetLogsCustomDestination**](LogsCustomDestinationsAPI.md#GetLogsCustomDestination) | **Get** /api/v2/logs/config/custom-destinations/{custom_destination_id} | Get a custom destination
[**ListLogsCustomDestinations**](LogsCustomDestinationsAPI.md#ListLogsCustomDestinations) | **Get** /api/v2/logs/config/custom-destinations | Get all custom destinations
[**UpdateLogsCustomDestination**](LogsCustomDestinationsAPI.md#UpdateLogsCustomDestination) | **Patch** /api/v2/logs/config/custom-destinations/{custom_destination_id} | Update a custom destination



## CreateLogsCustomDestination

> CustomDestinationResponse CreateLogsCustomDestination(ctx).Body(body).Execute()

Create a custom destination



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
	body := *openapiclient.NewCustomDestinationCreateRequest() // CustomDestinationCreateRequest | The definition of the new custom destination.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsCustomDestinationsAPI.CreateLogsCustomDestination(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsCustomDestinationsAPI.CreateLogsCustomDestination``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLogsCustomDestination`: CustomDestinationResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsCustomDestinationsAPI.CreateLogsCustomDestination`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateLogsCustomDestinationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CustomDestinationCreateRequest**](CustomDestinationCreateRequest.md) | The definition of the new custom destination. | 

### Return type

[**CustomDestinationResponse**](CustomDestinationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteLogsCustomDestination

> DeleteLogsCustomDestination(ctx, customDestinationId).Execute()

Delete a custom destination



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
	customDestinationId := "customDestinationId_example" // string | The ID of the custom destination.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.LogsCustomDestinationsAPI.DeleteLogsCustomDestination(context.Background(), customDestinationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsCustomDestinationsAPI.DeleteLogsCustomDestination``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customDestinationId** | **string** | The ID of the custom destination. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLogsCustomDestinationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLogsCustomDestination

> CustomDestinationResponse GetLogsCustomDestination(ctx, customDestinationId).Execute()

Get a custom destination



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
	customDestinationId := "customDestinationId_example" // string | The ID of the custom destination.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsCustomDestinationsAPI.GetLogsCustomDestination(context.Background(), customDestinationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsCustomDestinationsAPI.GetLogsCustomDestination``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogsCustomDestination`: CustomDestinationResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsCustomDestinationsAPI.GetLogsCustomDestination`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customDestinationId** | **string** | The ID of the custom destination. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogsCustomDestinationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CustomDestinationResponse**](CustomDestinationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLogsCustomDestinations

> CustomDestinationsResponse ListLogsCustomDestinations(ctx).Execute()

Get all custom destinations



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsCustomDestinationsAPI.ListLogsCustomDestinations(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsCustomDestinationsAPI.ListLogsCustomDestinations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLogsCustomDestinations`: CustomDestinationsResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsCustomDestinationsAPI.ListLogsCustomDestinations`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListLogsCustomDestinationsRequest struct via the builder pattern


### Return type

[**CustomDestinationsResponse**](CustomDestinationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateLogsCustomDestination

> CustomDestinationResponse UpdateLogsCustomDestination(ctx, customDestinationId).Body(body).Execute()

Update a custom destination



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
	customDestinationId := "customDestinationId_example" // string | The ID of the custom destination.
	body := *openapiclient.NewCustomDestinationUpdateRequest() // CustomDestinationUpdateRequest | New definition of the custom destination's fields.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsCustomDestinationsAPI.UpdateLogsCustomDestination(context.Background(), customDestinationId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsCustomDestinationsAPI.UpdateLogsCustomDestination``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateLogsCustomDestination`: CustomDestinationResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsCustomDestinationsAPI.UpdateLogsCustomDestination`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customDestinationId** | **string** | The ID of the custom destination. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateLogsCustomDestinationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CustomDestinationUpdateRequest**](CustomDestinationUpdateRequest.md) | New definition of the custom destination&#39;s fields. | 

### Return type

[**CustomDestinationResponse**](CustomDestinationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

