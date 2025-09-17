# \DomainAllowlistAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetDomainAllowlist**](DomainAllowlistAPI.md#GetDomainAllowlist) | **Get** /api/v2/domain_allowlist | Get Domain Allowlist
[**PatchDomainAllowlist**](DomainAllowlistAPI.md#PatchDomainAllowlist) | **Patch** /api/v2/domain_allowlist | Sets Domain Allowlist



## GetDomainAllowlist

> DomainAllowlistResponse GetDomainAllowlist(ctx).Execute()

Get Domain Allowlist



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
	resp, r, err := apiClient.DomainAllowlistAPI.GetDomainAllowlist(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainAllowlistAPI.GetDomainAllowlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDomainAllowlist`: DomainAllowlistResponse
	fmt.Fprintf(os.Stdout, "Response from `DomainAllowlistAPI.GetDomainAllowlist`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetDomainAllowlistRequest struct via the builder pattern


### Return type

[**DomainAllowlistResponse**](DomainAllowlistResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PatchDomainAllowlist

> DomainAllowlistResponse PatchDomainAllowlist(ctx).DomainAllowlistRequest(domainAllowlistRequest).Execute()

Sets Domain Allowlist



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
	domainAllowlistRequest := *openapiclient.NewDomainAllowlistRequest(*openapiclient.NewDomainAllowlist(openapiclient.DomainAllowlistType("domain_allowlist"))) // DomainAllowlistRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DomainAllowlistAPI.PatchDomainAllowlist(context.Background()).DomainAllowlistRequest(domainAllowlistRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DomainAllowlistAPI.PatchDomainAllowlist``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PatchDomainAllowlist`: DomainAllowlistResponse
	fmt.Fprintf(os.Stdout, "Response from `DomainAllowlistAPI.PatchDomainAllowlist`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPatchDomainAllowlistRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **domainAllowlistRequest** | [**DomainAllowlistRequest**](DomainAllowlistRequest.md) |  | 

### Return type

[**DomainAllowlistResponse**](DomainAllowlistResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

