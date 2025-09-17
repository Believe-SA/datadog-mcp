# \CloudNetworkMonitoringAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAggregatedConnections**](CloudNetworkMonitoringAPI.md#GetAggregatedConnections) | **Get** /api/v2/network/connections/aggregate | Get all aggregated connections
[**GetAggregatedDns**](CloudNetworkMonitoringAPI.md#GetAggregatedDns) | **Get** /api/v2/network/dns/aggregate | Get all aggregated DNS traffic



## GetAggregatedConnections

> SingleAggregatedConnectionResponseArray GetAggregatedConnections(ctx).From(from).To(to).GroupBy(groupBy).Tags(tags).Limit(limit).Execute()

Get all aggregated connections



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
	from := int64(789) // int64 | Unix timestamp (number of seconds since epoch) of the start of the query window. If not provided, the start of the query window is 15 minutes before the `to` timestamp. If neither `from` nor `to` are provided, the query window is `[now - 15m, now]`. (optional)
	to := int64(789) // int64 | Unix timestamp (number of seconds since epoch) of the end of the query window. If not provided, the end of the query window is the current time. If neither `from` nor `to` are provided, the query window is `[now - 15m, now]`. (optional)
	groupBy := "groupBy_example" // string | Comma-separated list of fields to group connections by. The maximum number of group_by(s) is 10. (optional)
	tags := "tags_example" // string | Comma-separated list of tags to filter connections by. (optional)
	limit := int32(56) // int32 | The number of connections to be returned. The maximum value is 7500. The default is 100. (optional) (default to 100)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudNetworkMonitoringAPI.GetAggregatedConnections(context.Background()).From(from).To(to).GroupBy(groupBy).Tags(tags).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudNetworkMonitoringAPI.GetAggregatedConnections``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAggregatedConnections`: SingleAggregatedConnectionResponseArray
	fmt.Fprintf(os.Stdout, "Response from `CloudNetworkMonitoringAPI.GetAggregatedConnections`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAggregatedConnectionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **int64** | Unix timestamp (number of seconds since epoch) of the start of the query window. If not provided, the start of the query window is 15 minutes before the &#x60;to&#x60; timestamp. If neither &#x60;from&#x60; nor &#x60;to&#x60; are provided, the query window is &#x60;[now - 15m, now]&#x60;. | 
 **to** | **int64** | Unix timestamp (number of seconds since epoch) of the end of the query window. If not provided, the end of the query window is the current time. If neither &#x60;from&#x60; nor &#x60;to&#x60; are provided, the query window is &#x60;[now - 15m, now]&#x60;. | 
 **groupBy** | **string** | Comma-separated list of fields to group connections by. The maximum number of group_by(s) is 10. | 
 **tags** | **string** | Comma-separated list of tags to filter connections by. | 
 **limit** | **int32** | The number of connections to be returned. The maximum value is 7500. The default is 100. | [default to 100]

### Return type

[**SingleAggregatedConnectionResponseArray**](SingleAggregatedConnectionResponseArray.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAggregatedDns

> SingleAggregatedDnsResponseArray GetAggregatedDns(ctx).From(from).To(to).GroupBy(groupBy).Tags(tags).Limit(limit).Execute()

Get all aggregated DNS traffic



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
	from := int64(789) // int64 | Unix timestamp (number of seconds since epoch) of the start of the query window. If not provided, the start of the query window is 15 minutes before the `to` timestamp. If neither `from` nor `to` are provided, the query window is `[now - 15m, now]`. (optional)
	to := int64(789) // int64 | Unix timestamp (number of seconds since epoch) of the end of the query window. If not provided, the end of the query window is the current time. If neither `from` nor `to` are provided, the query window is `[now - 15m, now]`. (optional)
	groupBy := "groupBy_example" // string | Comma-separated list of fields to group DNS traffic by. The server side defaults to `network.dns_query` if unspecified. `server_ungrouped` may be used if groups are not desired. The maximum number of group_by(s) is 10. (optional)
	tags := "tags_example" // string | Comma-separated list of tags to filter DNS traffic by. (optional)
	limit := int32(56) // int32 | The number of aggregated DNS entries to be returned. The maximum value is 7500. The default is 100. (optional) (default to 100)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudNetworkMonitoringAPI.GetAggregatedDns(context.Background()).From(from).To(to).GroupBy(groupBy).Tags(tags).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudNetworkMonitoringAPI.GetAggregatedDns``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAggregatedDns`: SingleAggregatedDnsResponseArray
	fmt.Fprintf(os.Stdout, "Response from `CloudNetworkMonitoringAPI.GetAggregatedDns`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAggregatedDnsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **int64** | Unix timestamp (number of seconds since epoch) of the start of the query window. If not provided, the start of the query window is 15 minutes before the &#x60;to&#x60; timestamp. If neither &#x60;from&#x60; nor &#x60;to&#x60; are provided, the query window is &#x60;[now - 15m, now]&#x60;. | 
 **to** | **int64** | Unix timestamp (number of seconds since epoch) of the end of the query window. If not provided, the end of the query window is the current time. If neither &#x60;from&#x60; nor &#x60;to&#x60; are provided, the query window is &#x60;[now - 15m, now]&#x60;. | 
 **groupBy** | **string** | Comma-separated list of fields to group DNS traffic by. The server side defaults to &#x60;network.dns_query&#x60; if unspecified. &#x60;server_ungrouped&#x60; may be used if groups are not desired. The maximum number of group_by(s) is 10. | 
 **tags** | **string** | Comma-separated list of tags to filter DNS traffic by. | 
 **limit** | **int32** | The number of aggregated DNS entries to be returned. The maximum value is 7500. The default is 100. | [default to 100]

### Return type

[**SingleAggregatedDnsResponseArray**](SingleAggregatedDnsResponseArray.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

