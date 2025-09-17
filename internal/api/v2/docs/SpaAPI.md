# \SpaAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetSPARecommendations**](SpaAPI.md#GetSPARecommendations) | **Get** /api/v2/spa/recommendations/{service}/{shard} | Get SPA Recommendations



## GetSPARecommendations

> RecommendationDocument GetSPARecommendations(ctx, shard, service).Execute()

Get SPA Recommendations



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
	shard := "shard_example" // string | The shard tag for a spark job, which differentiates jobs within the same service that have different resource needs
	service := "service_example" // string | The service name for a spark job

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SpaAPI.GetSPARecommendations(context.Background(), shard, service).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SpaAPI.GetSPARecommendations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSPARecommendations`: RecommendationDocument
	fmt.Fprintf(os.Stdout, "Response from `SpaAPI.GetSPARecommendations`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**shard** | **string** | The shard tag for a spark job, which differentiates jobs within the same service that have different resource needs | 
**service** | **string** | The service name for a spark job | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSPARecommendationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**RecommendationDocument**](RecommendationDocument.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

