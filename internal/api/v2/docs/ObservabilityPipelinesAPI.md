# \ObservabilityPipelinesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreatePipeline**](ObservabilityPipelinesAPI.md#CreatePipeline) | **Post** /api/v2/remote_config/products/obs_pipelines/pipelines | Create a new pipeline
[**DeletePipeline**](ObservabilityPipelinesAPI.md#DeletePipeline) | **Delete** /api/v2/remote_config/products/obs_pipelines/pipelines/{pipeline_id} | Delete a pipeline
[**GetPipeline**](ObservabilityPipelinesAPI.md#GetPipeline) | **Get** /api/v2/remote_config/products/obs_pipelines/pipelines/{pipeline_id} | Get a specific pipeline
[**ListPipelines**](ObservabilityPipelinesAPI.md#ListPipelines) | **Get** /api/v2/remote_config/products/obs_pipelines/pipelines | List pipelines
[**UpdatePipeline**](ObservabilityPipelinesAPI.md#UpdatePipeline) | **Put** /api/v2/remote_config/products/obs_pipelines/pipelines/{pipeline_id} | Update a pipeline
[**ValidatePipeline**](ObservabilityPipelinesAPI.md#ValidatePipeline) | **Post** /api/v2/remote_config/products/obs_pipelines/pipelines/validate | Validate an observability pipeline



## CreatePipeline

> ObservabilityPipeline CreatePipeline(ctx).ObservabilityPipelineSpec(observabilityPipelineSpec).Execute()

Create a new pipeline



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
	observabilityPipelineSpec := *openapiclient.NewObservabilityPipelineSpec(*openapiclient.NewObservabilityPipelineSpecData(*openapiclient.NewObservabilityPipelineDataAttributes(*openapiclient.NewObservabilityPipelineConfig([]openapiclient.ObservabilityPipelineConfigDestinationItem{openapiclient.ObservabilityPipelineConfigDestinationItem{AzureStorageDestination: openapiclient.NewAzureStorageDestination("my-log-container", "azure-storage-destination", []string{"Inputs_example"}, openapiclient.AzureStorageDestinationType("azure_storage"))}}, []openapiclient.ObservabilityPipelineConfigSourceItem{openapiclient.ObservabilityPipelineConfigSourceItem{ObservabilityPipelineAmazonDataFirehoseSource: openapiclient.NewObservabilityPipelineAmazonDataFirehoseSource("amazon-firehose-source", openapiclient.ObservabilityPipelineAmazonDataFirehoseSourceType("amazon_data_firehose"))}}), "Main Observability Pipeline"), "pipelines")) // ObservabilityPipelineSpec | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ObservabilityPipelinesAPI.CreatePipeline(context.Background()).ObservabilityPipelineSpec(observabilityPipelineSpec).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.CreatePipeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreatePipeline`: ObservabilityPipeline
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesAPI.CreatePipeline`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreatePipelineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **observabilityPipelineSpec** | [**ObservabilityPipelineSpec**](ObservabilityPipelineSpec.md) |  | 

### Return type

[**ObservabilityPipeline**](ObservabilityPipeline.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePipeline

> DeletePipeline(ctx, pipelineId).Execute()

Delete a pipeline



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
	pipelineId := "pipelineId_example" // string | The ID of the pipeline to delete.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ObservabilityPipelinesAPI.DeletePipeline(context.Background(), pipelineId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.DeletePipeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pipelineId** | **string** | The ID of the pipeline to delete. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeletePipelineRequest struct via the builder pattern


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


## GetPipeline

> ObservabilityPipeline GetPipeline(ctx, pipelineId).Execute()

Get a specific pipeline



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
	pipelineId := "pipelineId_example" // string | The ID of the pipeline to retrieve.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ObservabilityPipelinesAPI.GetPipeline(context.Background(), pipelineId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.GetPipeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPipeline`: ObservabilityPipeline
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesAPI.GetPipeline`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pipelineId** | **string** | The ID of the pipeline to retrieve. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetPipelineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ObservabilityPipeline**](ObservabilityPipeline.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListPipelines

> ListPipelinesResponse ListPipelines(ctx).PageSize(pageSize).PageNumber(pageNumber).Execute()

List pipelines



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
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ObservabilityPipelinesAPI.ListPipelines(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.ListPipelines``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListPipelines`: ListPipelinesResponse
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesAPI.ListPipelines`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListPipelinesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]

### Return type

[**ListPipelinesResponse**](ListPipelinesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdatePipeline

> ObservabilityPipeline UpdatePipeline(ctx, pipelineId).ObservabilityPipeline(observabilityPipeline).Execute()

Update a pipeline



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
	pipelineId := "pipelineId_example" // string | The ID of the pipeline to update.
	observabilityPipeline := *openapiclient.NewObservabilityPipeline(*openapiclient.NewObservabilityPipelineData(*openapiclient.NewObservabilityPipelineDataAttributes(*openapiclient.NewObservabilityPipelineConfig([]openapiclient.ObservabilityPipelineConfigDestinationItem{openapiclient.ObservabilityPipelineConfigDestinationItem{AzureStorageDestination: openapiclient.NewAzureStorageDestination("my-log-container", "azure-storage-destination", []string{"Inputs_example"}, openapiclient.AzureStorageDestinationType("azure_storage"))}}, []openapiclient.ObservabilityPipelineConfigSourceItem{openapiclient.ObservabilityPipelineConfigSourceItem{ObservabilityPipelineAmazonDataFirehoseSource: openapiclient.NewObservabilityPipelineAmazonDataFirehoseSource("amazon-firehose-source", openapiclient.ObservabilityPipelineAmazonDataFirehoseSourceType("amazon_data_firehose"))}}), "Main Observability Pipeline"), "3fa85f64-5717-4562-b3fc-2c963f66afa6", "pipelines")) // ObservabilityPipeline | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ObservabilityPipelinesAPI.UpdatePipeline(context.Background(), pipelineId).ObservabilityPipeline(observabilityPipeline).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.UpdatePipeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdatePipeline`: ObservabilityPipeline
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesAPI.UpdatePipeline`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**pipelineId** | **string** | The ID of the pipeline to update. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdatePipelineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **observabilityPipeline** | [**ObservabilityPipeline**](ObservabilityPipeline.md) |  | 

### Return type

[**ObservabilityPipeline**](ObservabilityPipeline.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidatePipeline

> ValidationResponse ValidatePipeline(ctx).ObservabilityPipelineSpec(observabilityPipelineSpec).Execute()

Validate an observability pipeline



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
	observabilityPipelineSpec := *openapiclient.NewObservabilityPipelineSpec(*openapiclient.NewObservabilityPipelineSpecData(*openapiclient.NewObservabilityPipelineDataAttributes(*openapiclient.NewObservabilityPipelineConfig([]openapiclient.ObservabilityPipelineConfigDestinationItem{openapiclient.ObservabilityPipelineConfigDestinationItem{AzureStorageDestination: openapiclient.NewAzureStorageDestination("my-log-container", "azure-storage-destination", []string{"Inputs_example"}, openapiclient.AzureStorageDestinationType("azure_storage"))}}, []openapiclient.ObservabilityPipelineConfigSourceItem{openapiclient.ObservabilityPipelineConfigSourceItem{ObservabilityPipelineAmazonDataFirehoseSource: openapiclient.NewObservabilityPipelineAmazonDataFirehoseSource("amazon-firehose-source", openapiclient.ObservabilityPipelineAmazonDataFirehoseSourceType("amazon_data_firehose"))}}), "Main Observability Pipeline"), "pipelines")) // ObservabilityPipelineSpec | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ObservabilityPipelinesAPI.ValidatePipeline(context.Background()).ObservabilityPipelineSpec(observabilityPipelineSpec).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesAPI.ValidatePipeline``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ValidatePipeline`: ValidationResponse
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesAPI.ValidatePipeline`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiValidatePipelineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **observabilityPipelineSpec** | [**ObservabilityPipelineSpec**](ObservabilityPipelineSpec.md) |  | 

### Return type

[**ValidationResponse**](ValidationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

