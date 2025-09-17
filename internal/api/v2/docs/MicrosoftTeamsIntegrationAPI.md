# \MicrosoftTeamsIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateTenantBasedHandle**](MicrosoftTeamsIntegrationAPI.md#CreateTenantBasedHandle) | **Post** /api/v2/integration/ms-teams/configuration/tenant-based-handles | Create tenant-based handle
[**CreateWorkflowsWebhookHandle**](MicrosoftTeamsIntegrationAPI.md#CreateWorkflowsWebhookHandle) | **Post** /api/v2/integration/ms-teams/configuration/workflows-webhook-handles | Create Workflows webhook handle
[**DeleteTenantBasedHandle**](MicrosoftTeamsIntegrationAPI.md#DeleteTenantBasedHandle) | **Delete** /api/v2/integration/ms-teams/configuration/tenant-based-handles/{handle_id} | Delete tenant-based handle
[**DeleteWorkflowsWebhookHandle**](MicrosoftTeamsIntegrationAPI.md#DeleteWorkflowsWebhookHandle) | **Delete** /api/v2/integration/ms-teams/configuration/workflows-webhook-handles/{handle_id} | Delete Workflows webhook handle
[**GetChannelByName**](MicrosoftTeamsIntegrationAPI.md#GetChannelByName) | **Get** /api/v2/integration/ms-teams/configuration/channel/{tenant_name}/{team_name}/{channel_name} | Get channel information by name
[**GetTenantBasedHandle**](MicrosoftTeamsIntegrationAPI.md#GetTenantBasedHandle) | **Get** /api/v2/integration/ms-teams/configuration/tenant-based-handles/{handle_id} | Get tenant-based handle information
[**GetWorkflowsWebhookHandle**](MicrosoftTeamsIntegrationAPI.md#GetWorkflowsWebhookHandle) | **Get** /api/v2/integration/ms-teams/configuration/workflows-webhook-handles/{handle_id} | Get Workflows webhook handle information
[**ListTenantBasedHandles**](MicrosoftTeamsIntegrationAPI.md#ListTenantBasedHandles) | **Get** /api/v2/integration/ms-teams/configuration/tenant-based-handles | Get all tenant-based handles
[**ListWorkflowsWebhookHandles**](MicrosoftTeamsIntegrationAPI.md#ListWorkflowsWebhookHandles) | **Get** /api/v2/integration/ms-teams/configuration/workflows-webhook-handles | Get all Workflows webhook handles
[**UpdateTenantBasedHandle**](MicrosoftTeamsIntegrationAPI.md#UpdateTenantBasedHandle) | **Patch** /api/v2/integration/ms-teams/configuration/tenant-based-handles/{handle_id} | Update tenant-based handle
[**UpdateWorkflowsWebhookHandle**](MicrosoftTeamsIntegrationAPI.md#UpdateWorkflowsWebhookHandle) | **Patch** /api/v2/integration/ms-teams/configuration/workflows-webhook-handles/{handle_id} | Update Workflows webhook handle



## CreateTenantBasedHandle

> MicrosoftTeamsTenantBasedHandleResponse CreateTenantBasedHandle(ctx).Body(body).Execute()

Create tenant-based handle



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
	body := *openapiclient.NewMicrosoftTeamsCreateTenantBasedHandleRequest(*openapiclient.NewMicrosoftTeamsTenantBasedHandleRequestData(*openapiclient.NewMicrosoftTeamsTenantBasedHandleRequestAttributes("fake-channel-id", "fake-handle-name", "00000000-0000-0000-0000-000000000000", "00000000-0000-0000-0000-000000000001"), openapiclient.MicrosoftTeamsTenantBasedHandleType("tenant-based-handle"))) // MicrosoftTeamsCreateTenantBasedHandleRequest | Tenant-based handle payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.CreateTenantBasedHandle(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.CreateTenantBasedHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTenantBasedHandle`: MicrosoftTeamsTenantBasedHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.CreateTenantBasedHandle`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateTenantBasedHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MicrosoftTeamsCreateTenantBasedHandleRequest**](MicrosoftTeamsCreateTenantBasedHandleRequest.md) | Tenant-based handle payload. | 

### Return type

[**MicrosoftTeamsTenantBasedHandleResponse**](MicrosoftTeamsTenantBasedHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateWorkflowsWebhookHandle

> MicrosoftTeamsWorkflowsWebhookHandleResponse CreateWorkflowsWebhookHandle(ctx).Body(body).Execute()

Create Workflows webhook handle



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
	body := *openapiclient.NewMicrosoftTeamsCreateWorkflowsWebhookHandleRequest(*openapiclient.NewMicrosoftTeamsWorkflowsWebhookHandleRequestData(*openapiclient.NewMicrosoftTeamsWorkflowsWebhookHandleRequestAttributes("fake-handle-name", "https://fake.url.com"), openapiclient.MicrosoftTeamsWorkflowsWebhookHandleType("workflows-webhook-handle"))) // MicrosoftTeamsCreateWorkflowsWebhookHandleRequest | Workflows Webhook handle payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.CreateWorkflowsWebhookHandle(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.CreateWorkflowsWebhookHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateWorkflowsWebhookHandle`: MicrosoftTeamsWorkflowsWebhookHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.CreateWorkflowsWebhookHandle`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateWorkflowsWebhookHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MicrosoftTeamsCreateWorkflowsWebhookHandleRequest**](MicrosoftTeamsCreateWorkflowsWebhookHandleRequest.md) | Workflows Webhook handle payload. | 

### Return type

[**MicrosoftTeamsWorkflowsWebhookHandleResponse**](MicrosoftTeamsWorkflowsWebhookHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTenantBasedHandle

> DeleteTenantBasedHandle(ctx, handleId).Execute()

Delete tenant-based handle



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
	handleId := "handleId_example" // string | Your tenant-based handle id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MicrosoftTeamsIntegrationAPI.DeleteTenantBasedHandle(context.Background(), handleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.DeleteTenantBasedHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your tenant-based handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTenantBasedHandleRequest struct via the builder pattern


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


## DeleteWorkflowsWebhookHandle

> DeleteWorkflowsWebhookHandle(ctx, handleId).Execute()

Delete Workflows webhook handle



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
	handleId := "handleId_example" // string | Your Workflows webhook handle id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MicrosoftTeamsIntegrationAPI.DeleteWorkflowsWebhookHandle(context.Background(), handleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.DeleteWorkflowsWebhookHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your Workflows webhook handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteWorkflowsWebhookHandleRequest struct via the builder pattern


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


## GetChannelByName

> MicrosoftTeamsGetChannelByNameResponse GetChannelByName(ctx, tenantName, teamName, channelName).Execute()

Get channel information by name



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
	tenantName := "tenantName_example" // string | Your tenant name.
	teamName := "teamName_example" // string | Your team name.
	channelName := "channelName_example" // string | Your channel name.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.GetChannelByName(context.Background(), tenantName, teamName, channelName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.GetChannelByName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetChannelByName`: MicrosoftTeamsGetChannelByNameResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.GetChannelByName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**tenantName** | **string** | Your tenant name. | 
**teamName** | **string** | Your team name. | 
**channelName** | **string** | Your channel name. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetChannelByNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




### Return type

[**MicrosoftTeamsGetChannelByNameResponse**](MicrosoftTeamsGetChannelByNameResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTenantBasedHandle

> MicrosoftTeamsTenantBasedHandleResponse GetTenantBasedHandle(ctx, handleId).Execute()

Get tenant-based handle information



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
	handleId := "handleId_example" // string | Your tenant-based handle id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.GetTenantBasedHandle(context.Background(), handleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.GetTenantBasedHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTenantBasedHandle`: MicrosoftTeamsTenantBasedHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.GetTenantBasedHandle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your tenant-based handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTenantBasedHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MicrosoftTeamsTenantBasedHandleResponse**](MicrosoftTeamsTenantBasedHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWorkflowsWebhookHandle

> MicrosoftTeamsWorkflowsWebhookHandleResponse GetWorkflowsWebhookHandle(ctx, handleId).Execute()

Get Workflows webhook handle information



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
	handleId := "handleId_example" // string | Your Workflows webhook handle id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.GetWorkflowsWebhookHandle(context.Background(), handleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.GetWorkflowsWebhookHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWorkflowsWebhookHandle`: MicrosoftTeamsWorkflowsWebhookHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.GetWorkflowsWebhookHandle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your Workflows webhook handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWorkflowsWebhookHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MicrosoftTeamsWorkflowsWebhookHandleResponse**](MicrosoftTeamsWorkflowsWebhookHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListTenantBasedHandles

> MicrosoftTeamsTenantBasedHandlesResponse ListTenantBasedHandles(ctx).TenantId(tenantId).Name(name).Execute()

Get all tenant-based handles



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
	tenantId := "tenantId_example" // string | Your tenant id. (optional)
	name := "name_example" // string | Your tenant-based handle name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.ListTenantBasedHandles(context.Background()).TenantId(tenantId).Name(name).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.ListTenantBasedHandles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTenantBasedHandles`: MicrosoftTeamsTenantBasedHandlesResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.ListTenantBasedHandles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListTenantBasedHandlesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **tenantId** | **string** | Your tenant id. | 
 **name** | **string** | Your tenant-based handle name. | 

### Return type

[**MicrosoftTeamsTenantBasedHandlesResponse**](MicrosoftTeamsTenantBasedHandlesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListWorkflowsWebhookHandles

> MicrosoftTeamsWorkflowsWebhookHandlesResponse ListWorkflowsWebhookHandles(ctx).Name(name).Execute()

Get all Workflows webhook handles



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
	name := "name_example" // string | Your Workflows webhook handle name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.ListWorkflowsWebhookHandles(context.Background()).Name(name).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.ListWorkflowsWebhookHandles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListWorkflowsWebhookHandles`: MicrosoftTeamsWorkflowsWebhookHandlesResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.ListWorkflowsWebhookHandles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListWorkflowsWebhookHandlesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **name** | **string** | Your Workflows webhook handle name. | 

### Return type

[**MicrosoftTeamsWorkflowsWebhookHandlesResponse**](MicrosoftTeamsWorkflowsWebhookHandlesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTenantBasedHandle

> MicrosoftTeamsTenantBasedHandleResponse UpdateTenantBasedHandle(ctx, handleId).Body(body).Execute()

Update tenant-based handle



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
	handleId := "handleId_example" // string | Your tenant-based handle id.
	body := *openapiclient.NewMicrosoftTeamsUpdateTenantBasedHandleRequest(*openapiclient.NewMicrosoftTeamsUpdateTenantBasedHandleRequestData(*openapiclient.NewMicrosoftTeamsTenantBasedHandleAttributes(), openapiclient.MicrosoftTeamsTenantBasedHandleType("tenant-based-handle"))) // MicrosoftTeamsUpdateTenantBasedHandleRequest | Tenant-based handle payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.UpdateTenantBasedHandle(context.Background(), handleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.UpdateTenantBasedHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTenantBasedHandle`: MicrosoftTeamsTenantBasedHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.UpdateTenantBasedHandle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your tenant-based handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTenantBasedHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MicrosoftTeamsUpdateTenantBasedHandleRequest**](MicrosoftTeamsUpdateTenantBasedHandleRequest.md) | Tenant-based handle payload. | 

### Return type

[**MicrosoftTeamsTenantBasedHandleResponse**](MicrosoftTeamsTenantBasedHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateWorkflowsWebhookHandle

> MicrosoftTeamsWorkflowsWebhookHandleResponse UpdateWorkflowsWebhookHandle(ctx, handleId).Body(body).Execute()

Update Workflows webhook handle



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
	handleId := "handleId_example" // string | Your Workflows webhook handle id.
	body := *openapiclient.NewMicrosoftTeamsUpdateWorkflowsWebhookHandleRequest(*openapiclient.NewMicrosoftTeamsUpdateWorkflowsWebhookHandleRequestData(*openapiclient.NewMicrosoftTeamsWorkflowsWebhookHandleAttributes(), openapiclient.MicrosoftTeamsWorkflowsWebhookHandleType("workflows-webhook-handle"))) // MicrosoftTeamsUpdateWorkflowsWebhookHandleRequest | Workflows Webhook handle payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MicrosoftTeamsIntegrationAPI.UpdateWorkflowsWebhookHandle(context.Background(), handleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MicrosoftTeamsIntegrationAPI.UpdateWorkflowsWebhookHandle``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateWorkflowsWebhookHandle`: MicrosoftTeamsWorkflowsWebhookHandleResponse
	fmt.Fprintf(os.Stdout, "Response from `MicrosoftTeamsIntegrationAPI.UpdateWorkflowsWebhookHandle`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handleId** | **string** | Your Workflows webhook handle id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateWorkflowsWebhookHandleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MicrosoftTeamsUpdateWorkflowsWebhookHandleRequest**](MicrosoftTeamsUpdateWorkflowsWebhookHandleRequest.md) | Workflows Webhook handle payload. | 

### Return type

[**MicrosoftTeamsWorkflowsWebhookHandleResponse**](MicrosoftTeamsWorkflowsWebhookHandleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

