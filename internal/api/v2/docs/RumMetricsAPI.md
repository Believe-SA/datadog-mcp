# \RumMetricsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateRumMetric**](RumMetricsAPI.md#CreateRumMetric) | **Post** /api/v2/rum/config/metrics | Create a rum-based metric
[**DeleteRumMetric**](RumMetricsAPI.md#DeleteRumMetric) | **Delete** /api/v2/rum/config/metrics/{metric_id} | Delete a rum-based metric
[**GetRumMetric**](RumMetricsAPI.md#GetRumMetric) | **Get** /api/v2/rum/config/metrics/{metric_id} | Get a rum-based metric
[**ListRumMetrics**](RumMetricsAPI.md#ListRumMetrics) | **Get** /api/v2/rum/config/metrics | Get all rum-based metrics
[**UpdateRumMetric**](RumMetricsAPI.md#UpdateRumMetric) | **Patch** /api/v2/rum/config/metrics/{metric_id} | Update a rum-based metric



## CreateRumMetric

> RumMetricResponse CreateRumMetric(ctx).Body(body).Execute()

Create a rum-based metric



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
	body := *openapiclient.NewRumMetricCreateRequest(*openapiclient.NewRumMetricCreateData(*openapiclient.NewRumMetricCreateAttributes(*openapiclient.NewRumMetricCompute(openapiclient.RumMetricComputeAggregationType("count")), openapiclient.RumMetricEventType("session")), "rum.sessions.webui.count", openapiclient.RumMetricType("rum_metrics"))) // RumMetricCreateRequest | The definition of the new rum-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumMetricsAPI.CreateRumMetric(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumMetricsAPI.CreateRumMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateRumMetric`: RumMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `RumMetricsAPI.CreateRumMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateRumMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RumMetricCreateRequest**](RumMetricCreateRequest.md) | The definition of the new rum-based metric. | 

### Return type

[**RumMetricResponse**](RumMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteRumMetric

> DeleteRumMetric(ctx, metricId).Execute()

Delete a rum-based metric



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
	metricId := "metricId_example" // string | The name of the rum-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.RumMetricsAPI.DeleteRumMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumMetricsAPI.DeleteRumMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the rum-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRumMetricRequest struct via the builder pattern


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


## GetRumMetric

> RumMetricResponse GetRumMetric(ctx, metricId).Execute()

Get a rum-based metric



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
	metricId := "metricId_example" // string | The name of the rum-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumMetricsAPI.GetRumMetric(context.Background(), metricId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumMetricsAPI.GetRumMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRumMetric`: RumMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `RumMetricsAPI.GetRumMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the rum-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRumMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RumMetricResponse**](RumMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListRumMetrics

> RumMetricsResponse ListRumMetrics(ctx).Execute()

Get all rum-based metrics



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
	resp, r, err := apiClient.RumMetricsAPI.ListRumMetrics(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumMetricsAPI.ListRumMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListRumMetrics`: RumMetricsResponse
	fmt.Fprintf(os.Stdout, "Response from `RumMetricsAPI.ListRumMetrics`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListRumMetricsRequest struct via the builder pattern


### Return type

[**RumMetricsResponse**](RumMetricsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateRumMetric

> RumMetricResponse UpdateRumMetric(ctx, metricId).Body(body).Execute()

Update a rum-based metric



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
	metricId := "metricId_example" // string | The name of the rum-based metric.
	body := *openapiclient.NewRumMetricUpdateRequest(*openapiclient.NewRumMetricUpdateData(*openapiclient.NewRumMetricUpdateAttributes(), openapiclient.RumMetricType("rum_metrics"))) // RumMetricUpdateRequest | New definition of the rum-based metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RumMetricsAPI.UpdateRumMetric(context.Background(), metricId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RumMetricsAPI.UpdateRumMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateRumMetric`: RumMetricResponse
	fmt.Fprintf(os.Stdout, "Response from `RumMetricsAPI.UpdateRumMetric`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricId** | **string** | The name of the rum-based metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateRumMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RumMetricUpdateRequest**](RumMetricUpdateRequest.md) | New definition of the rum-based metric. | 

### Return type

[**RumMetricResponse**](RumMetricResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

