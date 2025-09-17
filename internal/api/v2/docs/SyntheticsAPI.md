# \SyntheticsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetOnDemandConcurrencyCap**](SyntheticsAPI.md#GetOnDemandConcurrencyCap) | **Get** /api/v2/synthetics/settings/on_demand_concurrency_cap | Get the on-demand concurrency cap
[**SetOnDemandConcurrencyCap**](SyntheticsAPI.md#SetOnDemandConcurrencyCap) | **Post** /api/v2/synthetics/settings/on_demand_concurrency_cap | Save new value for on-demand concurrency cap



## GetOnDemandConcurrencyCap

> OnDemandConcurrencyCapResponse GetOnDemandConcurrencyCap(ctx).Execute()

Get the on-demand concurrency cap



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
	resp, r, err := apiClient.SyntheticsAPI.GetOnDemandConcurrencyCap(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SyntheticsAPI.GetOnDemandConcurrencyCap``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnDemandConcurrencyCap`: OnDemandConcurrencyCapResponse
	fmt.Fprintf(os.Stdout, "Response from `SyntheticsAPI.GetOnDemandConcurrencyCap`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnDemandConcurrencyCapRequest struct via the builder pattern


### Return type

[**OnDemandConcurrencyCapResponse**](OnDemandConcurrencyCapResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetOnDemandConcurrencyCap

> OnDemandConcurrencyCapResponse SetOnDemandConcurrencyCap(ctx).Body(body).Execute()

Save new value for on-demand concurrency cap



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
	body := *openapiclient.NewOnDemandConcurrencyCapAttributes() // OnDemandConcurrencyCapAttributes | .

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SyntheticsAPI.SetOnDemandConcurrencyCap(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SyntheticsAPI.SetOnDemandConcurrencyCap``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetOnDemandConcurrencyCap`: OnDemandConcurrencyCapResponse
	fmt.Fprintf(os.Stdout, "Response from `SyntheticsAPI.SetOnDemandConcurrencyCap`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetOnDemandConcurrencyCapRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**OnDemandConcurrencyCapAttributes**](OnDemandConcurrencyCapAttributes.md) | . | 

### Return type

[**OnDemandConcurrencyCapResponse**](OnDemandConcurrencyCapResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

