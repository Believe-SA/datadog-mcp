# \CloudflareIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateCloudflareAccount**](CloudflareIntegrationAPI.md#CreateCloudflareAccount) | **Post** /api/v2/integrations/cloudflare/accounts | Add Cloudflare account
[**DeleteCloudflareAccount**](CloudflareIntegrationAPI.md#DeleteCloudflareAccount) | **Delete** /api/v2/integrations/cloudflare/accounts/{account_id} | Delete Cloudflare account
[**GetCloudflareAccount**](CloudflareIntegrationAPI.md#GetCloudflareAccount) | **Get** /api/v2/integrations/cloudflare/accounts/{account_id} | Get Cloudflare account
[**ListCloudflareAccounts**](CloudflareIntegrationAPI.md#ListCloudflareAccounts) | **Get** /api/v2/integrations/cloudflare/accounts | List Cloudflare accounts
[**UpdateCloudflareAccount**](CloudflareIntegrationAPI.md#UpdateCloudflareAccount) | **Patch** /api/v2/integrations/cloudflare/accounts/{account_id} | Update Cloudflare account



## CreateCloudflareAccount

> CloudflareAccountResponse CreateCloudflareAccount(ctx).Body(body).Execute()

Add Cloudflare account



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
	body := *openapiclient.NewCloudflareAccountCreateRequest(*openapiclient.NewCloudflareAccountCreateRequestData(*openapiclient.NewCloudflareAccountCreateRequestAttributes("a94a8fe5ccb19ba61c4c0873d391e987982fbbd3", "test-name"), openapiclient.CloudflareAccountType("cloudflare-accounts"))) // CloudflareAccountCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudflareIntegrationAPI.CreateCloudflareAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudflareIntegrationAPI.CreateCloudflareAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCloudflareAccount`: CloudflareAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudflareIntegrationAPI.CreateCloudflareAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCloudflareAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CloudflareAccountCreateRequest**](CloudflareAccountCreateRequest.md) |  | 

### Return type

[**CloudflareAccountResponse**](CloudflareAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCloudflareAccount

> DeleteCloudflareAccount(ctx, accountId).Execute()

Delete Cloudflare account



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
	accountId := "accountId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudflareIntegrationAPI.DeleteCloudflareAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudflareIntegrationAPI.DeleteCloudflareAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCloudflareAccountRequest struct via the builder pattern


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


## GetCloudflareAccount

> CloudflareAccountResponse GetCloudflareAccount(ctx, accountId).Execute()

Get Cloudflare account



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
	accountId := "accountId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudflareIntegrationAPI.GetCloudflareAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudflareIntegrationAPI.GetCloudflareAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCloudflareAccount`: CloudflareAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudflareIntegrationAPI.GetCloudflareAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCloudflareAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CloudflareAccountResponse**](CloudflareAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCloudflareAccounts

> CloudflareAccountsResponse ListCloudflareAccounts(ctx).Execute()

List Cloudflare accounts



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
	resp, r, err := apiClient.CloudflareIntegrationAPI.ListCloudflareAccounts(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudflareIntegrationAPI.ListCloudflareAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCloudflareAccounts`: CloudflareAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudflareIntegrationAPI.ListCloudflareAccounts`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCloudflareAccountsRequest struct via the builder pattern


### Return type

[**CloudflareAccountsResponse**](CloudflareAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCloudflareAccount

> CloudflareAccountResponse UpdateCloudflareAccount(ctx, accountId).Body(body).Execute()

Update Cloudflare account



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
	accountId := "accountId_example" // string | None
	body := *openapiclient.NewCloudflareAccountUpdateRequest(*openapiclient.NewCloudflareAccountUpdateRequestData()) // CloudflareAccountUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudflareIntegrationAPI.UpdateCloudflareAccount(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudflareIntegrationAPI.UpdateCloudflareAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCloudflareAccount`: CloudflareAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudflareIntegrationAPI.UpdateCloudflareAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCloudflareAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CloudflareAccountUpdateRequest**](CloudflareAccountUpdateRequest.md) |  | 

### Return type

[**CloudflareAccountResponse**](CloudflareAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

