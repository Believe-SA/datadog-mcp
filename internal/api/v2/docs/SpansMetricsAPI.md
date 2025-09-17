# \SpansMetricsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSpansMetric**](SpansMetricsAPI.md#CreateSpansMetric) | **Post** /api/v2/apm/config/metrics | Create a span-based metric
[**DeleteSpansMetric**](SpansMetricsAPI.md#DeleteSpansMetric) | **Delete** /api/v2/apm/config/metrics/{metric_id} | Delete a span-based metric
[**GetSpansMetric**](SpansMetricsAPI.md#GetSpansMetric) | **Get** /api/v2/apm/config/metrics/{metric_id} | Get a span-based metric
[**ListSpansMetrics**](SpansMetricsAPI.md#ListSpansMetrics) | **Get** /api/v2/apm/config/metrics | Get all span-based metrics
[**UpdateSpansMetric**](SpansMetricsAPI.md#UpdateSpansMetric) | **Patch** /api/v2/apm/config/metrics/{metric_id} | Update a span-based metric



## CreateSpansMetric

> SpansMetricResponse CreateSpansMetric(ctx).Body(body).Execute()

Create a span-based metric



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
	body := *openapiclient.NewSpansMetricCreateRequest(*openapiclient.NewSpansMetricCreateData(*openapiclient.NewSpansMetricCreateAttributes(*openapiclient.NewSpansMetricCompute(openapiclient.SpansMetricComputeAggregationType("count"))), "my.metric", openapiclient.SpansMetricType("spans_metrics"))) // SpansMetricCreateRequest | The definition of the new span-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SpansMetricsAPI.CreateSpansMetric(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpansMetricsAPI.CreateSpansMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSpansMetric`: SpansMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `SpansMetricsAPI.CreateSpansMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSpansMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SpansMetricCreateRequest**](SpansMetricCreateRequest.md) | The definition of the new span-based metric. | 

### Return type

[**SpansMetricResponse**](SpansMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteSpansMetric

> DeleteSpansMetric(ctx, metricId).Execute()

Delete a span-based metric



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
	metricId := "metricId_example" // string | The name of the span-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SpansMetricsAPI.DeleteSpansMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpansMetricsAPI.DeleteSpansMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the span-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSpansMetricRequest struct via the builder pattern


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


## GetSpansMetric

> SpansMetricResponse GetSpansMetric(ctx, metricId).Execute()

Get a span-based metric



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
	metricId := "metricId_example" // string | The name of the span-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SpansMetricsAPI.GetSpansMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpansMetricsAPI.GetSpansMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSpansMetric`: SpansMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `SpansMetricsAPI.GetSpansMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the span-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSpansMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SpansMetricResponse**](SpansMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSpansMetrics

> SpansMetricsResponse ListSpansMetrics(ctx).Execute()

Get all span-based metrics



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
	resp, r, err := apiClient.SpansMetricsAPI.ListSpansMetrics(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpansMetricsAPI.ListSpansMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSpansMetrics`: SpansMetricsResponse
	fmt.Fprintf(os.Stdout, "Response from `SpansMetricsAPI.ListSpansMetrics`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListSpansMetricsRequest struct via the builder pattern


### Return type

[**SpansMetricsResponse**](SpansMetricsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateSpansMetric

> SpansMetricResponse UpdateSpansMetric(ctx, metricId).Body(body).Execute()

Update a span-based metric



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
	metricId := "metricId_example" // string | The name of the span-based metric.
	body := *openapiclient.NewSpansMetricUpdateRequest(*openapiclient.NewSpansMetricUpdateData(*openapiclient.NewSpansMetricUpdateAttributes(), openapiclient.SpansMetricType("spans_metrics"))) // SpansMetricUpdateRequest | New definition of the span-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SpansMetricsAPI.UpdateSpansMetric(context.Background(), metricId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpansMetricsAPI.UpdateSpansMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSpansMetric`: SpansMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `SpansMetricsAPI.UpdateSpansMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the span-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSpansMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SpansMetricUpdateRequest**](SpansMetricUpdateRequest.md) | New definition of the span-based metric. | 

### Return type

[**SpansMetricResponse**](SpansMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

