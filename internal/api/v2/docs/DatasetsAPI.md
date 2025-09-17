# \DatasetsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateDataset**](DatasetsAPI.md#CreateDataset) | **Post** /api/v2/datasets | Create a dataset
[**DeleteDataset**](DatasetsAPI.md#DeleteDataset) | **Delete** /api/v2/datasets/{dataset_id} | Delete a dataset
[**GetAllDatasets**](DatasetsAPI.md#GetAllDatasets) | **Get** /api/v2/datasets | Get all datasets
[**GetDataset**](DatasetsAPI.md#GetDataset) | **Get** /api/v2/datasets/{dataset_id} | Get a single dataset by ID
[**UpdateDataset**](DatasetsAPI.md#UpdateDataset) | **Put** /api/v2/datasets/{dataset_id} | Edit a dataset



## CreateDataset

> DatasetResponseSingle CreateDataset(ctx).Body(body).Execute()

Create a dataset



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
	body := *openapiclient.NewDatasetCreateRequest(*openapiclient.NewDatasetRequest(*openapiclient.NewDatasetAttributesRequest("Security Audit Dataset", []string{"role:94172442-be03-11e9-a77a-3b7612558ac1"}, []openapiclient.FiltersPerProduct{*openapiclient.NewFiltersPerProduct([]string{"@application.id:ABCD"}, "logs")}), openapiclient.DatasetType("dataset"))) // DatasetCreateRequest | Dataset payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DatasetsAPI.CreateDataset(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DatasetsAPI.CreateDataset``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDataset`: DatasetResponseSingle
	fmt.Fprintf(os.Stdout, "Response from `DatasetsAPI.CreateDataset`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDatasetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DatasetCreateRequest**](DatasetCreateRequest.md) | Dataset payload | 

### Return type

[**DatasetResponseSingle**](DatasetResponseSingle.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteDataset

> DeleteDataset(ctx, datasetId).Execute()

Delete a dataset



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
	datasetId := "0879ce27-29a1-481f-a12e-bc2a48ec9ae1" // string | The ID of a defined dataset.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DatasetsAPI.DeleteDataset(context.Background(), datasetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DatasetsAPI.DeleteDataset``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**datasetId** | **string** | The ID of a defined dataset. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteDatasetRequest struct via the builder pattern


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


## GetAllDatasets

> DatasetResponseMulti GetAllDatasets(ctx).Execute()

Get all datasets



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
	resp, r, err := apiClient.DatasetsAPI.GetAllDatasets(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DatasetsAPI.GetAllDatasets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAllDatasets`: DatasetResponseMulti
	fmt.Fprintf(os.Stdout, "Response from `DatasetsAPI.GetAllDatasets`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetAllDatasetsRequest struct via the builder pattern


### Return type

[**DatasetResponseMulti**](DatasetResponseMulti.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDataset

> DatasetResponseSingle GetDataset(ctx, datasetId).Execute()

Get a single dataset by ID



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
	datasetId := "0879ce27-29a1-481f-a12e-bc2a48ec9ae1" // string | The ID of a defined dataset.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DatasetsAPI.GetDataset(context.Background(), datasetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DatasetsAPI.GetDataset``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDataset`: DatasetResponseSingle
	fmt.Fprintf(os.Stdout, "Response from `DatasetsAPI.GetDataset`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**datasetId** | **string** | The ID of a defined dataset. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDatasetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DatasetResponseSingle**](DatasetResponseSingle.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDataset

> DatasetResponseSingle UpdateDataset(ctx, datasetId).Body(body).Execute()

Edit a dataset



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
	datasetId := "0879ce27-29a1-481f-a12e-bc2a48ec9ae1" // string | The ID of a defined dataset.
	body := *openapiclient.NewDatasetUpdateRequest(*openapiclient.NewDatasetRequest(*openapiclient.NewDatasetAttributesRequest("Security Audit Dataset", []string{"role:94172442-be03-11e9-a77a-3b7612558ac1"}, []openapiclient.FiltersPerProduct{*openapiclient.NewFiltersPerProduct([]string{"@application.id:ABCD"}, "logs")}), openapiclient.DatasetType("dataset"))) // DatasetUpdateRequest | Dataset payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DatasetsAPI.UpdateDataset(context.Background(), datasetId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DatasetsAPI.UpdateDataset``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDataset`: DatasetResponseSingle
	fmt.Fprintf(os.Stdout, "Response from `DatasetsAPI.UpdateDataset`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**datasetId** | **string** | The ID of a defined dataset. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDatasetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**DatasetUpdateRequest**](DatasetUpdateRequest.md) | Dataset payload | 

### Return type

[**DatasetResponseSingle**](DatasetResponseSingle.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

