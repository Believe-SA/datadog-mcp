# \ActionConnectionAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateActionConnection**](ActionConnectionAPI.md#CreateActionConnection) | **Post** /api/v2/actions/connections | Create a new Action Connection
[**DeleteActionConnection**](ActionConnectionAPI.md#DeleteActionConnection) | **Delete** /api/v2/actions/connections/{connection_id} | Delete an existing Action Connection
[**GetActionConnection**](ActionConnectionAPI.md#GetActionConnection) | **Get** /api/v2/actions/connections/{connection_id} | Get an existing Action Connection
[**GetAppKeyRegistration**](ActionConnectionAPI.md#GetAppKeyRegistration) | **Get** /api/v2/actions/app_key_registrations/{app_key_id} | Get an existing App Key Registration
[**ListAppKeyRegistrations**](ActionConnectionAPI.md#ListAppKeyRegistrations) | **Get** /api/v2/actions/app_key_registrations | List App Key Registrations
[**RegisterAppKey**](ActionConnectionAPI.md#RegisterAppKey) | **Put** /api/v2/actions/app_key_registrations/{app_key_id} | Register a new App Key
[**UnregisterAppKey**](ActionConnectionAPI.md#UnregisterAppKey) | **Delete** /api/v2/actions/app_key_registrations/{app_key_id} | Unregister an App Key
[**UpdateActionConnection**](ActionConnectionAPI.md#UpdateActionConnection) | **Patch** /api/v2/actions/connections/{connection_id} | Update an existing Action Connection



## CreateActionConnection

> CreateActionConnectionResponse CreateActionConnection(ctx).CreateActionConnectionRequest(createActionConnectionRequest).Execute()

Create a new Action Connection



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
	createActionConnectionRequest := *openapiclient.NewCreateActionConnectionRequest(*openapiclient.NewActionConnectionData(*openapiclient.NewActionConnectionAttributes(openapiclient.ActionConnectionIntegration{AWSIntegration: openapiclient.NewAWSIntegration(*openapiclient.NewAWSAssumeRole("111222333444", "my-role", openapiclient.AWSAssumeRoleType("AWSAssumeRole")), openapiclient.AWSIntegrationType("AWS"))}, "My AWS Connection"), openapiclient.ActionConnectionDataType("action_connection"))) // CreateActionConnectionRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.CreateActionConnection(context.Background()).CreateActionConnectionRequest(createActionConnectionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.CreateActionConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateActionConnection`: CreateActionConnectionResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.CreateActionConnection`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateActionConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createActionConnectionRequest** | [**CreateActionConnectionRequest**](CreateActionConnectionRequest.md) |  | 

### Return type

[**CreateActionConnectionResponse**](CreateActionConnectionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteActionConnection

> DeleteActionConnection(ctx, connectionId).Execute()

Delete an existing Action Connection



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
	connectionId := "connectionId_example" // string | The ID of the action connection

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ActionConnectionAPI.DeleteActionConnection(context.Background(), connectionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.DeleteActionConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | The ID of the action connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteActionConnectionRequest struct via the builder pattern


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


## GetActionConnection

> GetActionConnectionResponse GetActionConnection(ctx, connectionId).Execute()

Get an existing Action Connection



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
	connectionId := "connectionId_example" // string | The ID of the action connection

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.GetActionConnection(context.Background(), connectionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.GetActionConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetActionConnection`: GetActionConnectionResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.GetActionConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | The ID of the action connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetActionConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetActionConnectionResponse**](GetActionConnectionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAppKeyRegistration

> GetAppKeyRegistrationResponse GetAppKeyRegistration(ctx, appKeyId).Execute()

Get an existing App Key Registration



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
	appKeyId := "appKeyId_example" // string | The ID of the app key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.GetAppKeyRegistration(context.Background(), appKeyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.GetAppKeyRegistration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAppKeyRegistration`: GetAppKeyRegistrationResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.GetAppKeyRegistration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appKeyId** | **string** | The ID of the app key | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAppKeyRegistrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetAppKeyRegistrationResponse**](GetAppKeyRegistrationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAppKeyRegistrations

> ListAppKeyRegistrationsResponse ListAppKeyRegistrations(ctx).PageSize(pageSize).PageNumber(pageNumber).Execute()

List App Key Registrations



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
	pageSize := int64(789) // int64 | The number of App Key Registrations to return per page. (optional)
	pageNumber := int64(789) // int64 | The page number to return. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.ListAppKeyRegistrations(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.ListAppKeyRegistrations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAppKeyRegistrations`: ListAppKeyRegistrationsResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.ListAppKeyRegistrations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAppKeyRegistrationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | The number of App Key Registrations to return per page. | 
 **pageNumber** | **int64** | The page number to return. | 

### Return type

[**ListAppKeyRegistrationsResponse**](ListAppKeyRegistrationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RegisterAppKey

> RegisterAppKeyResponse RegisterAppKey(ctx, appKeyId).Execute()

Register a new App Key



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
	appKeyId := "appKeyId_example" // string | The ID of the app key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.RegisterAppKey(context.Background(), appKeyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.RegisterAppKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegisterAppKey`: RegisterAppKeyResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.RegisterAppKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appKeyId** | **string** | The ID of the app key | 

### Other Parameters

Other parameters are passed through a pointer to a apiRegisterAppKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RegisterAppKeyResponse**](RegisterAppKeyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnregisterAppKey

> UnregisterAppKey(ctx, appKeyId).Execute()

Unregister an App Key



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
	appKeyId := "appKeyId_example" // string | The ID of the app key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ActionConnectionAPI.UnregisterAppKey(context.Background(), appKeyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.UnregisterAppKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appKeyId** | **string** | The ID of the app key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnregisterAppKeyRequest struct via the builder pattern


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


## UpdateActionConnection

> UpdateActionConnectionResponse UpdateActionConnection(ctx, connectionId).UpdateActionConnectionRequest(updateActionConnectionRequest).Execute()

Update an existing Action Connection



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
	connectionId := "connectionId_example" // string | The ID of the action connection
	updateActionConnectionRequest := *openapiclient.NewUpdateActionConnectionRequest(*openapiclient.NewActionConnectionDataUpdate(*openapiclient.NewActionConnectionAttributesUpdate(), openapiclient.ActionConnectionDataType("action_connection"))) // UpdateActionConnectionRequest | Update an existing Action Connection request body

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionConnectionAPI.UpdateActionConnection(context.Background(), connectionId).UpdateActionConnectionRequest(updateActionConnectionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionConnectionAPI.UpdateActionConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateActionConnection`: UpdateActionConnectionResponse
	fmt.Fprintf(os.Stdout, "Response from `ActionConnectionAPI.UpdateActionConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | The ID of the action connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateActionConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateActionConnectionRequest** | [**UpdateActionConnectionRequest**](UpdateActionConnectionRequest.md) | Update an existing Action Connection request body | 

### Return type

[**UpdateActionConnectionResponse**](UpdateActionConnectionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

