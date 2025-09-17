# \MetricsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateBulkTagsMetricsConfiguration**](MetricsAPI.md#CreateBulkTagsMetricsConfiguration) | **Post** /api/v2/metrics/config/bulk-tags | Configure tags for multiple metrics
[**CreateTagConfiguration**](MetricsAPI.md#CreateTagConfiguration) | **Post** /api/v2/metrics/{metric_name}/tags | Create a tag configuration
[**DeleteBulkTagsMetricsConfiguration**](MetricsAPI.md#DeleteBulkTagsMetricsConfiguration) | **Delete** /api/v2/metrics/config/bulk-tags | Delete tags for multiple metrics
[**DeleteTagConfiguration**](MetricsAPI.md#DeleteTagConfiguration) | **Delete** /api/v2/metrics/{metric_name}/tags | Delete a tag configuration
[**EstimateMetricsOutputSeries**](MetricsAPI.md#EstimateMetricsOutputSeries) | **Get** /api/v2/metrics/{metric_name}/estimate | Tag Configuration Cardinality Estimator
[**GetMetricTagCardinalityDetails**](MetricsAPI.md#GetMetricTagCardinalityDetails) | **Get** /api/v2/metrics/{metric_name}/tag-cardinalities | Get tag key cardinality details
[**ListActiveMetricConfigurations**](MetricsAPI.md#ListActiveMetricConfigurations) | **Get** /api/v2/metrics/{metric_name}/active-configurations | List active tags and aggregations
[**ListMetricAssets**](MetricsAPI.md#ListMetricAssets) | **Get** /api/v2/metrics/{metric_name}/assets | Related Assets to a Metric
[**ListTagConfigurationByName**](MetricsAPI.md#ListTagConfigurationByName) | **Get** /api/v2/metrics/{metric_name}/tags | List tag configuration by name
[**ListTagConfigurations**](MetricsAPI.md#ListTagConfigurations) | **Get** /api/v2/metrics | Get a list of metrics
[**ListTagsByMetricName**](MetricsAPI.md#ListTagsByMetricName) | **Get** /api/v2/metrics/{metric_name}/all-tags | List tags by metric name
[**ListVolumesByMetricName**](MetricsAPI.md#ListVolumesByMetricName) | **Get** /api/v2/metrics/{metric_name}/volumes | List distinct metric volumes by metric name
[**QueryScalarData**](MetricsAPI.md#QueryScalarData) | **Post** /api/v2/query/scalar | Query scalar data across multiple products
[**QueryTimeseriesData**](MetricsAPI.md#QueryTimeseriesData) | **Post** /api/v2/query/timeseries | Query timeseries data across multiple products
[**SubmitMetrics**](MetricsAPI.md#SubmitMetrics) | **Post** /api/v2/series | Submit metrics
[**UpdateTagConfiguration**](MetricsAPI.md#UpdateTagConfiguration) | **Patch** /api/v2/metrics/{metric_name}/tags | Update a tag configuration



## CreateBulkTagsMetricsConfiguration

> MetricBulkTagConfigResponse CreateBulkTagsMetricsConfiguration(ctx).Body(body).Execute()

Configure tags for multiple metrics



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
	body := *openapiclient.NewMetricBulkTagConfigCreateRequest(*openapiclient.NewMetricBulkTagConfigCreate("kafka.lag", openapiclient.MetricBulkConfigureTagsType("metric_bulk_configure_tags"))) // MetricBulkTagConfigCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.CreateBulkTagsMetricsConfiguration(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.CreateBulkTagsMetricsConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateBulkTagsMetricsConfiguration`: MetricBulkTagConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.CreateBulkTagsMetricsConfiguration`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateBulkTagsMetricsConfigurationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MetricBulkTagConfigCreateRequest**](MetricBulkTagConfigCreateRequest.md) |  | 

### Return type

[**MetricBulkTagConfigResponse**](MetricBulkTagConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateTagConfiguration

> MetricTagConfigurationResponse CreateTagConfiguration(ctx, metricName).Body(body).Execute()

Create a tag configuration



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.
	body := *openapiclient.NewMetricTagConfigurationCreateRequest(*openapiclient.NewMetricTagConfigurationCreateData("test.metric.latency", openapiclient.MetricTagConfigurationType("manage_tags"))) // MetricTagConfigurationCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.CreateTagConfiguration(context.Background(), metricName).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.CreateTagConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTagConfiguration`: MetricTagConfigurationResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.CreateTagConfiguration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateTagConfigurationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MetricTagConfigurationCreateRequest**](MetricTagConfigurationCreateRequest.md) |  | 

### Return type

[**MetricTagConfigurationResponse**](MetricTagConfigurationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteBulkTagsMetricsConfiguration

> MetricBulkTagConfigResponse DeleteBulkTagsMetricsConfiguration(ctx).Body(body).Execute()

Delete tags for multiple metrics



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
	body := *openapiclient.NewMetricBulkTagConfigDeleteRequest(*openapiclient.NewMetricBulkTagConfigDelete("kafka.lag", openapiclient.MetricBulkConfigureTagsType("metric_bulk_configure_tags"))) // MetricBulkTagConfigDeleteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.DeleteBulkTagsMetricsConfiguration(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.DeleteBulkTagsMetricsConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteBulkTagsMetricsConfiguration`: MetricBulkTagConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.DeleteBulkTagsMetricsConfiguration`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBulkTagsMetricsConfigurationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MetricBulkTagConfigDeleteRequest**](MetricBulkTagConfigDeleteRequest.md) |  | 

### Return type

[**MetricBulkTagConfigResponse**](MetricBulkTagConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTagConfiguration

> DeleteTagConfiguration(ctx, metricName).Execute()

Delete a tag configuration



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MetricsAPI.DeleteTagConfiguration(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.DeleteTagConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTagConfigurationRequest struct via the builder pattern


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


## EstimateMetricsOutputSeries

> MetricEstimateResponse EstimateMetricsOutputSeries(ctx, metricName).FilterGroups(filterGroups).FilterHoursAgo(filterHoursAgo).FilterNumAggregations(filterNumAggregations).FilterPct(filterPct).FilterTimespanH(filterTimespanH).Execute()

Tag Configuration Cardinality Estimator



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.
	filterGroups := "app,host" // string | Filtered tag keys that the metric is configured to query with. (optional)
	filterHoursAgo := int32(49) // int32 | The number of hours of look back (from now) to estimate cardinality with. If unspecified, it defaults to 0 hours. (optional)
	filterNumAggregations := int32(1) // int32 | Deprecated. Number of aggregations has no impact on volume. (optional)
	filterPct := true // bool | A boolean, for distribution metrics only, to estimate cardinality if the metric includes additional percentile aggregators. (optional)
	filterTimespanH := int32(6) // int32 | A window, in hours, from the look back to estimate cardinality with. The minimum and default is 1 hour. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.EstimateMetricsOutputSeries(context.Background(), metricName).FilterGroups(filterGroups).FilterHoursAgo(filterHoursAgo).FilterNumAggregations(filterNumAggregations).FilterPct(filterPct).FilterTimespanH(filterTimespanH).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.EstimateMetricsOutputSeries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EstimateMetricsOutputSeries`: MetricEstimateResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.EstimateMetricsOutputSeries`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEstimateMetricsOutputSeriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filterGroups** | **string** | Filtered tag keys that the metric is configured to query with. | 
 **filterHoursAgo** | **int32** | The number of hours of look back (from now) to estimate cardinality with. If unspecified, it defaults to 0 hours. | 
 **filterNumAggregations** | **int32** | Deprecated. Number of aggregations has no impact on volume. | 
 **filterPct** | **bool** | A boolean, for distribution metrics only, to estimate cardinality if the metric includes additional percentile aggregators. | 
 **filterTimespanH** | **int32** | A window, in hours, from the look back to estimate cardinality with. The minimum and default is 1 hour. | 

### Return type

[**MetricEstimateResponse**](MetricEstimateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMetricTagCardinalityDetails

> MetricTagCardinalitiesResponse GetMetricTagCardinalityDetails(ctx, metricName).Execute()

Get tag key cardinality details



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.GetMetricTagCardinalityDetails(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.GetMetricTagCardinalityDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMetricTagCardinalityDetails`: MetricTagCardinalitiesResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.GetMetricTagCardinalityDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMetricTagCardinalityDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetricTagCardinalitiesResponse**](MetricTagCardinalitiesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListActiveMetricConfigurations

> MetricSuggestedTagsAndAggregationsResponse ListActiveMetricConfigurations(ctx, metricName).WindowSeconds(windowSeconds).Execute()

List active tags and aggregations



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.
	windowSeconds := int64(7200) // int64 | The number of seconds of look back (from now). Default value is 604,800 (1 week), minimum value is 7200 (2 hours), maximum value is 2,630,000 (1 month). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListActiveMetricConfigurations(context.Background(), metricName).WindowSeconds(windowSeconds).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListActiveMetricConfigurations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListActiveMetricConfigurations`: MetricSuggestedTagsAndAggregationsResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListActiveMetricConfigurations`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListActiveMetricConfigurationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **windowSeconds** | **int64** | The number of seconds of look back (from now). Default value is 604,800 (1 week), minimum value is 7200 (2 hours), maximum value is 2,630,000 (1 month). | 

### Return type

[**MetricSuggestedTagsAndAggregationsResponse**](MetricSuggestedTagsAndAggregationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMetricAssets

> MetricAssetsResponse ListMetricAssets(ctx, metricName).Execute()

Related Assets to a Metric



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListMetricAssets(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListMetricAssets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMetricAssets`: MetricAssetsResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListMetricAssets`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMetricAssetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetricAssetsResponse**](MetricAssetsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListTagConfigurationByName

> MetricTagConfigurationResponse ListTagConfigurationByName(ctx, metricName).Execute()

List tag configuration by name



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListTagConfigurationByName(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListTagConfigurationByName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTagConfigurationByName`: MetricTagConfigurationResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListTagConfigurationByName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListTagConfigurationByNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetricTagConfigurationResponse**](MetricTagConfigurationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListTagConfigurations

> MetricsAndMetricTagConfigurationsResponse ListTagConfigurations(ctx).FilterConfigured(filterConfigured).FilterTagsConfigured(filterTagsConfigured).FilterMetricType(filterMetricType).FilterIncludePercentiles(filterIncludePercentiles).FilterQueried(filterQueried).FilterTags(filterTags).FilterRelatedAssets(filterRelatedAssets).WindowSeconds(windowSeconds).PageSize(pageSize).PageCursor(pageCursor).Execute()

Get a list of metrics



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
	filterConfigured := true // bool | Filter custom metrics that have configured tags. (optional)
	filterTagsConfigured := "app" // string | Filter tag configurations by configured tags. (optional)
	filterMetricType := openapiclient.MetricTagConfigurationMetricTypeCategory("non_distribution") // MetricTagConfigurationMetricTypeCategory | Filter metrics by metric type. (optional) (default to "distribution")
	filterIncludePercentiles := true // bool | Filter distributions with additional percentile aggregations enabled or disabled. (optional)
	filterQueried := true // bool | (Preview) Filter custom metrics that have or have not been queried in the specified window[seconds]. If no window is provided or the window is less than 2 hours, a default of 2 hours will be applied. (optional)
	filterTags := "env IN (staging,test) AND service:web" // string | Filter metrics that have been submitted with the given tags. Supports boolean and wildcard expressions. Can only be combined with the filter[queried] filter. (optional)
	filterRelatedAssets := true // bool | (Preview) Filter metrics that are used in dashboards, monitors, notebooks, SLOs. (optional)
	windowSeconds := int64(3600) // int64 | The number of seconds of look back (from now) to apply to a filter[tag] or filter[queried] query. Default value is 3600 (1 hour), maximum value is 2,592,000 (30 days). (optional)
	pageSize := int32(56) // int32 | Maximum number of results returned. (optional) (default to 10000)
	pageCursor := "pageCursor_example" // string | String to query the next page of results. This key is provided with each valid response from the API in `meta.pagination.next_cursor`. Once the `meta.pagination.next_cursor` key is null, all pages have been retrieved. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListTagConfigurations(context.Background()).FilterConfigured(filterConfigured).FilterTagsConfigured(filterTagsConfigured).FilterMetricType(filterMetricType).FilterIncludePercentiles(filterIncludePercentiles).FilterQueried(filterQueried).FilterTags(filterTags).FilterRelatedAssets(filterRelatedAssets).WindowSeconds(windowSeconds).PageSize(pageSize).PageCursor(pageCursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListTagConfigurations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTagConfigurations`: MetricsAndMetricTagConfigurationsResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListTagConfigurations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListTagConfigurationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterConfigured** | **bool** | Filter custom metrics that have configured tags. | 
 **filterTagsConfigured** | **string** | Filter tag configurations by configured tags. | 
 **filterMetricType** | [**MetricTagConfigurationMetricTypeCategory**](MetricTagConfigurationMetricTypeCategory.md) | Filter metrics by metric type. | [default to &quot;distribution&quot;]
 **filterIncludePercentiles** | **bool** | Filter distributions with additional percentile aggregations enabled or disabled. | 
 **filterQueried** | **bool** | (Preview) Filter custom metrics that have or have not been queried in the specified window[seconds]. If no window is provided or the window is less than 2 hours, a default of 2 hours will be applied. | 
 **filterTags** | **string** | Filter metrics that have been submitted with the given tags. Supports boolean and wildcard expressions. Can only be combined with the filter[queried] filter. | 
 **filterRelatedAssets** | **bool** | (Preview) Filter metrics that are used in dashboards, monitors, notebooks, SLOs. | 
 **windowSeconds** | **int64** | The number of seconds of look back (from now) to apply to a filter[tag] or filter[queried] query. Default value is 3600 (1 hour), maximum value is 2,592,000 (30 days). | 
 **pageSize** | **int32** | Maximum number of results returned. | [default to 10000]
 **pageCursor** | **string** | String to query the next page of results. This key is provided with each valid response from the API in &#x60;meta.pagination.next_cursor&#x60;. Once the &#x60;meta.pagination.next_cursor&#x60; key is null, all pages have been retrieved. | 

### Return type

[**MetricsAndMetricTagConfigurationsResponse**](MetricsAndMetricTagConfigurationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListTagsByMetricName

> MetricAllTagsResponse ListTagsByMetricName(ctx, metricName).Execute()

List tags by metric name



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListTagsByMetricName(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListTagsByMetricName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTagsByMetricName`: MetricAllTagsResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListTagsByMetricName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListTagsByMetricNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetricAllTagsResponse**](MetricAllTagsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListVolumesByMetricName

> MetricVolumesResponse ListVolumesByMetricName(ctx, metricName).Execute()

List distinct metric volumes by metric name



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.ListVolumesByMetricName(context.Background(), metricName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.ListVolumesByMetricName``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListVolumesByMetricName`: MetricVolumesResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.ListVolumesByMetricName`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListVolumesByMetricNameRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MetricVolumesResponse**](MetricVolumesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## QueryScalarData

> ScalarFormulaQueryResponse QueryScalarData(ctx).Body(body).Execute()

Query scalar data across multiple products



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
	body := *openapiclient.NewScalarFormulaQueryRequest(*openapiclient.NewScalarFormulaRequest(*openapiclient.NewScalarFormulaRequestAttributes(int64(1568899800000), []openapiclient.ScalarQuery{openapiclient.ScalarQuery{EventsScalarQuery: openapiclient.NewEventsScalarQuery(*openapiclient.NewEventsCompute(openapiclient.EventsAggregation("count")), openapiclient.EventsDataSource("logs"))}}, int64(1568923200000)), openapiclient.ScalarFormulaRequestType("scalar_request"))) // ScalarFormulaQueryRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.QueryScalarData(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.QueryScalarData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `QueryScalarData`: ScalarFormulaQueryResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.QueryScalarData`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQueryScalarDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ScalarFormulaQueryRequest**](ScalarFormulaQueryRequest.md) |  | 

### Return type

[**ScalarFormulaQueryResponse**](ScalarFormulaQueryResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## QueryTimeseriesData

> TimeseriesFormulaQueryResponse QueryTimeseriesData(ctx).Body(body).Execute()

Query timeseries data across multiple products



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
	body := *openapiclient.NewTimeseriesFormulaQueryRequest(*openapiclient.NewTimeseriesFormulaRequest(*openapiclient.NewTimeseriesFormulaRequestAttributes(int64(1568899800000), []openapiclient.TimeseriesQuery{openapiclient.TimeseriesQuery{EventsTimeseriesQuery: openapiclient.NewEventsTimeseriesQuery(*openapiclient.NewEventsCompute(openapiclient.EventsAggregation("count")), openapiclient.EventsDataSource("logs"))}}, int64(1568923200000)), openapiclient.TimeseriesFormulaRequestType("timeseries_request"))) // TimeseriesFormulaQueryRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.QueryTimeseriesData(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.QueryTimeseriesData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `QueryTimeseriesData`: TimeseriesFormulaQueryResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.QueryTimeseriesData`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiQueryTimeseriesDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**TimeseriesFormulaQueryRequest**](TimeseriesFormulaQueryRequest.md) |  | 

### Return type

[**TimeseriesFormulaQueryResponse**](TimeseriesFormulaQueryResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SubmitMetrics

> IntakePayloadAccepted SubmitMetrics(ctx).Body(body).ContentEncoding(contentEncoding).Execute()

Submit metrics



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
	body := *openapiclient.NewMetricPayload([]openapiclient.MetricSeries{*openapiclient.NewMetricSeries("system.load.1", []openapiclient.MetricPoint{*openapiclient.NewMetricPoint()})}) // MetricPayload | 
	contentEncoding := openapiclient.MetricContentEncoding("deflate") // MetricContentEncoding | HTTP header used to compress the media-type. (optional) (default to "deflate")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.SubmitMetrics(context.Background()).Body(body).ContentEncoding(contentEncoding).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.SubmitMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SubmitMetrics`: IntakePayloadAccepted
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.SubmitMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSubmitMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MetricPayload**](MetricPayload.md) |  | 
 **contentEncoding** | [**MetricContentEncoding**](MetricContentEncoding.md) | HTTP header used to compress the media-type. | [default to &quot;deflate&quot;]

### Return type

[**IntakePayloadAccepted**](IntakePayloadAccepted.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTagConfiguration

> MetricTagConfigurationResponse UpdateTagConfiguration(ctx, metricName).Body(body).Execute()

Update a tag configuration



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
	metricName := "dist.http.endpoint.request" // string | The name of the metric.
	body := *openapiclient.NewMetricTagConfigurationUpdateRequest(*openapiclient.NewMetricTagConfigurationUpdateData("test.metric.latency", openapiclient.MetricTagConfigurationType("manage_tags"))) // MetricTagConfigurationUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.UpdateTagConfiguration(context.Background(), metricName).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.UpdateTagConfiguration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTagConfiguration`: MetricTagConfigurationResponse
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.UpdateTagConfiguration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**metricName** | **string** | The name of the metric. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTagConfigurationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MetricTagConfigurationUpdateRequest**](MetricTagConfigurationUpdateRequest.md) |  | 

### Return type

[**MetricTagConfigurationResponse**](MetricTagConfigurationResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

