# \IPAllowlistAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetIPAllowlist**](IPAllowlistAPI.md#GetIPAllowlist) | **Get** /api/v2/ip_allowlist | Get IP Allowlist
[**UpdateIPAllowlist**](IPAllowlistAPI.md#UpdateIPAllowlist) | **Patch** /api/v2/ip_allowlist | Update IP Allowlist



## GetIPAllowlist

> IPAllowlistResponse GetIPAllowlist(ctx).Execute()

Get IP Allowlist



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
	resp, r, err := apiClient.IPAllowlistAPI.GetIPAllowlist(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAllowlistAPI.GetIPAllowlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIPAllowlist`: IPAllowlistResponse
	fmt.Fprintf(os.Stdout, "Response from `IPAllowlistAPI.GetIPAllowlist`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetIPAllowlistRequest struct via the builder pattern


### Return type

[**IPAllowlistResponse**](IPAllowlistResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIPAllowlist

> IPAllowlistResponse UpdateIPAllowlist(ctx).Body(body).Execute()

Update IP Allowlist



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
	body := *openapiclient.NewIPAllowlistUpdateRequest(*openapiclient.NewIPAllowlistData(openapiclient.IPAllowlistType("ip_allowlist"))) // IPAllowlistUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IPAllowlistAPI.UpdateIPAllowlist(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IPAllowlistAPI.UpdateIPAllowlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIPAllowlist`: IPAllowlistResponse
	fmt.Fprintf(os.Stdout, "Response from `IPAllowlistAPI.UpdateIPAllowlist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIPAllowlistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**IPAllowlistUpdateRequest**](IPAllowlistUpdateRequest.md) |  | 

### Return type

[**IPAllowlistResponse**](IPAllowlistResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

