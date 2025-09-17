# \WorkflowAutomationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelWorkflowInstance**](WorkflowAutomationAPI.md#CancelWorkflowInstance) | **Put** /api/v2/workflows/{workflow_id}/instances/{instance_id}/cancel | Cancel a workflow instance
[**CreateWorkflow**](WorkflowAutomationAPI.md#CreateWorkflow) | **Post** /api/v2/workflows | Create a Workflow
[**CreateWorkflowInstance**](WorkflowAutomationAPI.md#CreateWorkflowInstance) | **Post** /api/v2/workflows/{workflow_id}/instances | Execute a workflow
[**DeleteWorkflow**](WorkflowAutomationAPI.md#DeleteWorkflow) | **Delete** /api/v2/workflows/{workflow_id} | Delete an existing Workflow
[**GetWorkflow**](WorkflowAutomationAPI.md#GetWorkflow) | **Get** /api/v2/workflows/{workflow_id} | Get an existing Workflow
[**GetWorkflowInstance**](WorkflowAutomationAPI.md#GetWorkflowInstance) | **Get** /api/v2/workflows/{workflow_id}/instances/{instance_id} | Get a workflow instance
[**ListWorkflowInstances**](WorkflowAutomationAPI.md#ListWorkflowInstances) | **Get** /api/v2/workflows/{workflow_id}/instances | List workflow instances
[**UpdateWorkflow**](WorkflowAutomationAPI.md#UpdateWorkflow) | **Patch** /api/v2/workflows/{workflow_id} | Update an existing Workflow



## CancelWorkflowInstance

> WorklflowCancelInstanceResponse CancelWorkflowInstance(ctx, workflowId, instanceId).Execute()

Cancel a workflow instance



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
	workflowId := "workflowId_example" // string | The ID of the workflow.
	instanceId := "instanceId_example" // string | The ID of the workflow instance.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.CancelWorkflowInstance(context.Background(), workflowId, instanceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.CancelWorkflowInstance``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelWorkflowInstance`: WorklflowCancelInstanceResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.CancelWorkflowInstance`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 
**instanceId** | **string** | The ID of the workflow instance. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelWorkflowInstanceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorklflowCancelInstanceResponse**](WorklflowCancelInstanceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateWorkflow

> CreateWorkflowResponse CreateWorkflow(ctx).CreateWorkflowRequest(createWorkflowRequest).Execute()

Create a Workflow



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
	createWorkflowRequest := *openapiclient.NewCreateWorkflowRequest(*openapiclient.NewWorkflowData(*openapiclient.NewWorkflowDataAttributes("Name_example", *openapiclient.NewSpec()), openapiclient.WorkflowDataType("workflows"))) // CreateWorkflowRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.CreateWorkflow(context.Background()).CreateWorkflowRequest(createWorkflowRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.CreateWorkflow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateWorkflow`: CreateWorkflowResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.CreateWorkflow`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateWorkflowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createWorkflowRequest** | [**CreateWorkflowRequest**](CreateWorkflowRequest.md) |  | 

### Return type

[**CreateWorkflowResponse**](CreateWorkflowResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateWorkflowInstance

> WorkflowInstanceCreateResponse CreateWorkflowInstance(ctx, workflowId).Body(body).Execute()

Execute a workflow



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
	workflowId := "workflowId_example" // string | The ID of the workflow.
	body := *openapiclient.NewWorkflowInstanceCreateRequest() // WorkflowInstanceCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.CreateWorkflowInstance(context.Background(), workflowId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.CreateWorkflowInstance``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateWorkflowInstance`: WorkflowInstanceCreateResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.CreateWorkflowInstance`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateWorkflowInstanceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**WorkflowInstanceCreateRequest**](WorkflowInstanceCreateRequest.md) |  | 

### Return type

[**WorkflowInstanceCreateResponse**](WorkflowInstanceCreateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteWorkflow

> DeleteWorkflow(ctx, workflowId).Execute()

Delete an existing Workflow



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
	workflowId := "workflowId_example" // string | The ID of the workflow.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.WorkflowAutomationAPI.DeleteWorkflow(context.Background(), workflowId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.DeleteWorkflow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteWorkflowRequest struct via the builder pattern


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


## GetWorkflow

> GetWorkflowResponse GetWorkflow(ctx, workflowId).Execute()

Get an existing Workflow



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
	workflowId := "workflowId_example" // string | The ID of the workflow.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.GetWorkflow(context.Background(), workflowId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.GetWorkflow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWorkflow`: GetWorkflowResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.GetWorkflow`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWorkflowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetWorkflowResponse**](GetWorkflowResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetWorkflowInstance

> WorklflowGetInstanceResponse GetWorkflowInstance(ctx, workflowId, instanceId).Execute()

Get a workflow instance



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
	workflowId := "workflowId_example" // string | The ID of the workflow.
	instanceId := "instanceId_example" // string | The ID of the workflow instance.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.GetWorkflowInstance(context.Background(), workflowId, instanceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.GetWorkflowInstance``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWorkflowInstance`: WorklflowGetInstanceResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.GetWorkflowInstance`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 
**instanceId** | **string** | The ID of the workflow instance. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWorkflowInstanceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**WorklflowGetInstanceResponse**](WorklflowGetInstanceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListWorkflowInstances

> WorkflowListInstancesResponse ListWorkflowInstances(ctx, workflowId).PageSize(pageSize).PageNumber(pageNumber).Execute()

List workflow instances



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
	workflowId := "workflowId_example" // string | The ID of the workflow.
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.ListWorkflowInstances(context.Background(), workflowId).PageSize(pageSize).PageNumber(pageNumber).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.ListWorkflowInstances``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListWorkflowInstances`: WorkflowListInstancesResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.ListWorkflowInstances`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListWorkflowInstancesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]

### Return type

[**WorkflowListInstancesResponse**](WorkflowListInstancesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateWorkflow

> UpdateWorkflowResponse UpdateWorkflow(ctx, workflowId).UpdateWorkflowRequest(updateWorkflowRequest).Execute()

Update an existing Workflow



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
	workflowId := "workflowId_example" // string | The ID of the workflow.
	updateWorkflowRequest := *openapiclient.NewUpdateWorkflowRequest(*openapiclient.NewWorkflowDataUpdate(*openapiclient.NewWorkflowDataUpdateAttributes(), openapiclient.WorkflowDataType("workflows"))) // UpdateWorkflowRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WorkflowAutomationAPI.UpdateWorkflow(context.Background(), workflowId).UpdateWorkflowRequest(updateWorkflowRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WorkflowAutomationAPI.UpdateWorkflow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateWorkflow`: UpdateWorkflowResponse
	fmt.Fprintf(os.Stdout, "Response from `WorkflowAutomationAPI.UpdateWorkflow`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workflowId** | **string** | The ID of the workflow. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateWorkflowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateWorkflowRequest** | [**UpdateWorkflowRequest**](UpdateWorkflowRequest.md) |  | 

### Return type

[**UpdateWorkflowResponse**](UpdateWorkflowResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

