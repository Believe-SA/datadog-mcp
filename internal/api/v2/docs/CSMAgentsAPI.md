# \CSMAgentsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListAllCSMAgents**](CSMAgentsAPI.md#ListAllCSMAgents) | **Get** /api/v2/csm/onboarding/agents | Get all CSM Agents
[**ListAllCSMServerlessAgents**](CSMAgentsAPI.md#ListAllCSMServerlessAgents) | **Get** /api/v2/csm/onboarding/serverless/agents | Get all CSM Serverless Agents



## ListAllCSMAgents

> CsmAgentsResponse ListAllCSMAgents(ctx).Page(page).Size(size).Query(query).OrderDirection(orderDirection).Execute()

Get all CSM Agents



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
	page := int32(2) // int32 | The page index for pagination (zero-based). (optional)
	size := int32(12) // int32 | The number of items to include in a single page. (optional)
	query := "hostname:COMP-T2H4J27423" // string | A search query string to filter results (for example, `hostname:COMP-T2H4J27423`). (optional)
	orderDirection := openapiclient.OrderDirection("asc") // OrderDirection | The sort direction for results. Use `asc` for ascending or `desc` for descending. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMAgentsAPI.ListAllCSMAgents(context.Background()).Page(page).Size(size).Query(query).OrderDirection(orderDirection).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMAgentsAPI.ListAllCSMAgents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAllCSMAgents`: CsmAgentsResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMAgentsAPI.ListAllCSMAgents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAllCSMAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | The page index for pagination (zero-based). | 
 **size** | **int32** | The number of items to include in a single page. | 
 **query** | **string** | A search query string to filter results (for example, &#x60;hostname:COMP-T2H4J27423&#x60;). | 
 **orderDirection** | [**OrderDirection**](OrderDirection.md) | The sort direction for results. Use &#x60;asc&#x60; for ascending or &#x60;desc&#x60; for descending. | 

### Return type

[**CsmAgentsResponse**](CsmAgentsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAllCSMServerlessAgents

> CsmAgentsResponse ListAllCSMServerlessAgents(ctx).Page(page).Size(size).Query(query).OrderDirection(orderDirection).Execute()

Get all CSM Serverless Agents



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
	page := int32(2) // int32 | The page index for pagination (zero-based). (optional)
	size := int32(12) // int32 | The number of items to include in a single page. (optional)
	query := "hostname:COMP-T2H4J27423" // string | A search query string to filter results (for example, `hostname:COMP-T2H4J27423`). (optional)
	orderDirection := openapiclient.OrderDirection("asc") // OrderDirection | The sort direction for results. Use `asc` for ascending or `desc` for descending. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMAgentsAPI.ListAllCSMServerlessAgents(context.Background()).Page(page).Size(size).Query(query).OrderDirection(orderDirection).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMAgentsAPI.ListAllCSMServerlessAgents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAllCSMServerlessAgents`: CsmAgentsResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMAgentsAPI.ListAllCSMServerlessAgents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAllCSMServerlessAgentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | The page index for pagination (zero-based). | 
 **size** | **int32** | The number of items to include in a single page. | 
 **query** | **string** | A search query string to filter results (for example, &#x60;hostname:COMP-T2H4J27423&#x60;). | 
 **orderDirection** | [**OrderDirection**](OrderDirection.md) | The sort direction for results. Use &#x60;asc&#x60; for ascending or &#x60;desc&#x60; for descending. | 

### Return type

[**CsmAgentsResponse**](CsmAgentsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

