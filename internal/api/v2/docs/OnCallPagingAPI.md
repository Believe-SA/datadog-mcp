# \OnCallPagingAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AcknowledgeOnCallPage**](OnCallPagingAPI.md#AcknowledgeOnCallPage) | **Post** /api/v2/on-call/pages/{page_id}/acknowledge | Acknowledge On-Call Page
[**CreateOnCallPage**](OnCallPagingAPI.md#CreateOnCallPage) | **Post** /api/v2/on-call/pages | Create On-Call Page
[**EscalateOnCallPage**](OnCallPagingAPI.md#EscalateOnCallPage) | **Post** /api/v2/on-call/pages/{page_id}/escalate | Escalate On-Call Page
[**ResolveOnCallPage**](OnCallPagingAPI.md#ResolveOnCallPage) | **Post** /api/v2/on-call/pages/{page_id}/resolve | Resolve On-Call Page



## AcknowledgeOnCallPage

> AcknowledgeOnCallPage(ctx, pageId).Execute()

Acknowledge On-Call Page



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
	pageId := "15e74b8b-f865-48d0-bcc5-453323ed2c8f" // string | The page ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OnCallPagingAPI.AcknowledgeOnCallPage(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallPagingAPI.AcknowledgeOnCallPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** | The page ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiAcknowledgeOnCallPageRequest struct via the builder pattern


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


## CreateOnCallPage

> CreatePageResponse CreateOnCallPage(ctx).CreatePageRequest(createPageRequest).Execute()

Create On-Call Page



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
	createPageRequest := *openapiclient.NewCreatePageRequest() // CreatePageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallPagingAPI.CreateOnCallPage(context.Background()).CreatePageRequest(createPageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallPagingAPI.CreateOnCallPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOnCallPage`: CreatePageResponse
	fmt.Fprintf(os.Stdout, "Response from `OnCallPagingAPI.CreateOnCallPage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOnCallPageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createPageRequest** | [**CreatePageRequest**](CreatePageRequest.md) |  | 

### Return type

[**CreatePageResponse**](CreatePageResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EscalateOnCallPage

> EscalateOnCallPage(ctx, pageId).Execute()

Escalate On-Call Page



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
	pageId := "15e74b8b-f865-48d0-bcc5-453323ed2c8f" // string | The page ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OnCallPagingAPI.EscalateOnCallPage(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallPagingAPI.EscalateOnCallPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** | The page ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEscalateOnCallPageRequest struct via the builder pattern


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


## ResolveOnCallPage

> ResolveOnCallPage(ctx, pageId).Execute()

Resolve On-Call Page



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
	pageId := "15e74b8b-f865-48d0-bcc5-453323ed2c8f" // string | The page ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OnCallPagingAPI.ResolveOnCallPage(context.Background(), pageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallPagingAPI.ResolveOnCallPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pageId** | **string** | The page ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiResolveOnCallPageRequest struct via the builder pattern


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

