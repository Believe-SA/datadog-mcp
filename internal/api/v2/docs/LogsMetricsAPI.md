# \LogsMetricsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateLogsMetric**](LogsMetricsAPI.md#CreateLogsMetric) | **Post** /api/v2/logs/config/metrics | Create a log-based metric
[**DeleteLogsMetric**](LogsMetricsAPI.md#DeleteLogsMetric) | **Delete** /api/v2/logs/config/metrics/{metric_id} | Delete a log-based metric
[**GetLogsMetric**](LogsMetricsAPI.md#GetLogsMetric) | **Get** /api/v2/logs/config/metrics/{metric_id} | Get a log-based metric
[**ListLogsMetrics**](LogsMetricsAPI.md#ListLogsMetrics) | **Get** /api/v2/logs/config/metrics | Get all log-based metrics
[**UpdateLogsMetric**](LogsMetricsAPI.md#UpdateLogsMetric) | **Patch** /api/v2/logs/config/metrics/{metric_id} | Update a log-based metric



## CreateLogsMetric

> LogsMetricResponse CreateLogsMetric(ctx).Body(body).Execute()

Create a log-based metric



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
	body := *openapiclient.NewLogsMetricCreateRequest(*openapiclient.NewLogsMetricCreateData(*openapiclient.NewLogsMetricCreateAttributes(*openapiclient.NewLogsMetricCompute(openapiclient.LogsMetricComputeAggregationType("count"))), "logs.page.load.count", openapiclient.LogsMetricType("logs_metrics"))) // LogsMetricCreateRequest | The definition of the new log-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsMetricsAPI.CreateLogsMetric(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsMetricsAPI.CreateLogsMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateLogsMetric`: LogsMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsMetricsAPI.CreateLogsMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateLogsMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**LogsMetricCreateRequest**](LogsMetricCreateRequest.md) | The definition of the new log-based metric. | 

### Return type

[**LogsMetricResponse**](LogsMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteLogsMetric

> DeleteLogsMetric(ctx, metricId).Execute()

Delete a log-based metric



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
	metricId := "metricId_example" // string | The name of the log-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.LogsMetricsAPI.DeleteLogsMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsMetricsAPI.DeleteLogsMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the log-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLogsMetricRequest struct via the builder pattern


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


## GetLogsMetric

> LogsMetricResponse GetLogsMetric(ctx, metricId).Execute()

Get a log-based metric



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
	metricId := "metricId_example" // string | The name of the log-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsMetricsAPI.GetLogsMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsMetricsAPI.GetLogsMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLogsMetric`: LogsMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsMetricsAPI.GetLogsMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the log-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLogsMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**LogsMetricResponse**](LogsMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListLogsMetrics

> LogsMetricsResponse ListLogsMetrics(ctx).Execute()

Get all log-based metrics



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
	resp, r, err := apiClient.LogsMetricsAPI.ListLogsMetrics(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsMetricsAPI.ListLogsMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListLogsMetrics`: LogsMetricsResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsMetricsAPI.ListLogsMetrics`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListLogsMetricsRequest struct via the builder pattern


### Return type

[**LogsMetricsResponse**](LogsMetricsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateLogsMetric

> LogsMetricResponse UpdateLogsMetric(ctx, metricId).Body(body).Execute()

Update a log-based metric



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
	metricId := "metricId_example" // string | The name of the log-based metric.
	body := *openapiclient.NewLogsMetricUpdateRequest(*openapiclient.NewLogsMetricUpdateData(*openapiclient.NewLogsMetricUpdateAttributes(), openapiclient.LogsMetricType("logs_metrics"))) // LogsMetricUpdateRequest | New definition of the log-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LogsMetricsAPI.UpdateLogsMetric(context.Background(), metricId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LogsMetricsAPI.UpdateLogsMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateLogsMetric`: LogsMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `LogsMetricsAPI.UpdateLogsMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the log-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateLogsMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**LogsMetricUpdateRequest**](LogsMetricUpdateRequest.md) | New definition of the log-based metric. | 

### Return type

[**LogsMetricResponse**](LogsMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

