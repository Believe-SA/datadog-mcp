# \AgentlessScanningAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateAwsOnDemandTask**](AgentlessScanningAPI.md#CreateAwsOnDemandTask) | **Post** /api/v2/agentless_scanning/ondemand/aws | Post an AWS on demand task
[**CreateAwsScanOptions**](AgentlessScanningAPI.md#CreateAwsScanOptions) | **Post** /api/v2/agentless_scanning/accounts/aws | Post AWS Scan Options
[**DeleteAwsScanOptions**](AgentlessScanningAPI.md#DeleteAwsScanOptions) | **Delete** /api/v2/agentless_scanning/accounts/aws/{account_id} | Delete AWS Scan Options
[**GetAwsOnDemandTask**](AgentlessScanningAPI.md#GetAwsOnDemandTask) | **Get** /api/v2/agentless_scanning/ondemand/aws/{task_id} | Get AWS On Demand task by id
[**GetAwsScanOptions**](AgentlessScanningAPI.md#GetAwsScanOptions) | **Get** /api/v2/agentless_scanning/accounts/aws/{account_id} | Get AWS scan options
[**ListAwsOnDemandTasks**](AgentlessScanningAPI.md#ListAwsOnDemandTasks) | **Get** /api/v2/agentless_scanning/ondemand/aws | Get AWS On Demand tasks
[**ListAwsScanOptions**](AgentlessScanningAPI.md#ListAwsScanOptions) | **Get** /api/v2/agentless_scanning/accounts/aws | List AWS Scan Options
[**UpdateAwsScanOptions**](AgentlessScanningAPI.md#UpdateAwsScanOptions) | **Patch** /api/v2/agentless_scanning/accounts/aws/{account_id} | Patch AWS Scan Options



## CreateAwsOnDemandTask

> AwsOnDemandResponse CreateAwsOnDemandTask(ctx).Body(body).Execute()

Post an AWS on demand task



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
	body := *openapiclient.NewAwsOnDemandCreateRequest(*openapiclient.NewAwsOnDemandCreateData(*openapiclient.NewAwsOnDemandCreateAttributes("arn:aws:ec2:us-east-1:727000456123:instance/i-0eabb50529b67a1ba"), openapiclient.AwsOnDemandType("aws_resource"))) // AwsOnDemandCreateRequest | The definition of the on demand task.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentlessScanningAPI.CreateAwsOnDemandTask(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.CreateAwsOnDemandTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAwsOnDemandTask`: AwsOnDemandResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.CreateAwsOnDemandTask`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAwsOnDemandTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AwsOnDemandCreateRequest**](AwsOnDemandCreateRequest.md) | The definition of the on demand task. | 

### Return type

[**AwsOnDemandResponse**](AwsOnDemandResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateAwsScanOptions

> AwsScanOptionsResponse CreateAwsScanOptions(ctx).Body(body).Execute()

Post AWS Scan Options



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
	body := *openapiclient.NewAwsScanOptionsCreateRequest(*openapiclient.NewAwsScanOptionsCreateData(*openapiclient.NewAwsScanOptionsCreateAttributes(true, false, true, true), "123456789012", openapiclient.AwsScanOptionsType("aws_scan_options"))) // AwsScanOptionsCreateRequest | The definition of the new scan options.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentlessScanningAPI.CreateAwsScanOptions(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.CreateAwsScanOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAwsScanOptions`: AwsScanOptionsResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.CreateAwsScanOptions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAwsScanOptionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AwsScanOptionsCreateRequest**](AwsScanOptionsCreateRequest.md) | The definition of the new scan options. | 

### Return type

[**AwsScanOptionsResponse**](AwsScanOptionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAwsScanOptions

> DeleteAwsScanOptions(ctx, accountId).Execute()

Delete AWS Scan Options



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
	accountId := "123456789012" // string | The ID of an AWS account.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentlessScanningAPI.DeleteAwsScanOptions(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.DeleteAwsScanOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | The ID of an AWS account. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAwsScanOptionsRequest struct via the builder pattern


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


## GetAwsOnDemandTask

> AwsOnDemandResponse GetAwsOnDemandTask(ctx, taskId).Execute()

Get AWS On Demand task by id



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
	taskId := "6d09294c-9ad9-42fd-a759-a0c1599b4828" // string | The UUID of the task.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentlessScanningAPI.GetAwsOnDemandTask(context.Background(), taskId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.GetAwsOnDemandTask``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAwsOnDemandTask`: AwsOnDemandResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.GetAwsOnDemandTask`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**taskId** | **string** | The UUID of the task. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAwsOnDemandTaskRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AwsOnDemandResponse**](AwsOnDemandResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAwsScanOptions

> AwsScanOptionsResponse GetAwsScanOptions(ctx, accountId).Execute()

Get AWS scan options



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
	accountId := "123456789012" // string | The ID of an AWS account.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentlessScanningAPI.GetAwsScanOptions(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.GetAwsScanOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAwsScanOptions`: AwsScanOptionsResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.GetAwsScanOptions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | The ID of an AWS account. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAwsScanOptionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AwsScanOptionsResponse**](AwsScanOptionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAwsOnDemandTasks

> AwsOnDemandListResponse ListAwsOnDemandTasks(ctx).Execute()

Get AWS On Demand tasks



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
	resp, r, err := apiClient.AgentlessScanningAPI.ListAwsOnDemandTasks(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.ListAwsOnDemandTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAwsOnDemandTasks`: AwsOnDemandListResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.ListAwsOnDemandTasks`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListAwsOnDemandTasksRequest struct via the builder pattern


### Return type

[**AwsOnDemandListResponse**](AwsOnDemandListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAwsScanOptions

> AwsScanOptionsListResponse ListAwsScanOptions(ctx).Execute()

List AWS Scan Options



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
	resp, r, err := apiClient.AgentlessScanningAPI.ListAwsScanOptions(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.ListAwsScanOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAwsScanOptions`: AwsScanOptionsListResponse
	fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningAPI.ListAwsScanOptions`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListAwsScanOptionsRequest struct via the builder pattern


### Return type

[**AwsScanOptionsListResponse**](AwsScanOptionsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAwsScanOptions

> UpdateAwsScanOptions(ctx, accountId).Body(body).Execute()

Patch AWS Scan Options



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
	accountId := "123456789012" // string | The ID of an AWS account.
	body := *openapiclient.NewAwsScanOptionsUpdateRequest(*openapiclient.NewAwsScanOptionsUpdateData(*openapiclient.NewAwsScanOptionsUpdateAttributes(), "123456789012", openapiclient.AwsScanOptionsType("aws_scan_options"))) // AwsScanOptionsUpdateRequest | New definition of the scan options.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentlessScanningAPI.UpdateAwsScanOptions(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningAPI.UpdateAwsScanOptions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | The ID of an AWS account. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAwsScanOptionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**AwsScanOptionsUpdateRequest**](AwsScanOptionsUpdateRequest.md) | New definition of the scan options. | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

