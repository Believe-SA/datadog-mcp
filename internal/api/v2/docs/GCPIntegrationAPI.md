# \GCPIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateGCPSTSAccount**](GCPIntegrationAPI.md#CreateGCPSTSAccount) | **Post** /api/v2/integration/gcp/accounts | Create a new entry for your service account
[**DeleteGCPSTSAccount**](GCPIntegrationAPI.md#DeleteGCPSTSAccount) | **Delete** /api/v2/integration/gcp/accounts/{account_id} | Delete an STS enabled GCP Account
[**GetGCPSTSDelegate**](GCPIntegrationAPI.md#GetGCPSTSDelegate) | **Get** /api/v2/integration/gcp/sts_delegate | List delegate account
[**ListGCPSTSAccounts**](GCPIntegrationAPI.md#ListGCPSTSAccounts) | **Get** /api/v2/integration/gcp/accounts | List all GCP STS-enabled service accounts
[**MakeGCPSTSDelegate**](GCPIntegrationAPI.md#MakeGCPSTSDelegate) | **Post** /api/v2/integration/gcp/sts_delegate | Create a Datadog GCP principal
[**UpdateGCPSTSAccount**](GCPIntegrationAPI.md#UpdateGCPSTSAccount) | **Patch** /api/v2/integration/gcp/accounts/{account_id} | Update STS Service Account



## CreateGCPSTSAccount

> GCPSTSServiceAccountResponse CreateGCPSTSAccount(ctx).Body(body).Execute()

Create a new entry for your service account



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
	body := *openapiclient.NewGCPSTSServiceAccountCreateRequest() // GCPSTSServiceAccountCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GCPIntegrationAPI.CreateGCPSTSAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.CreateGCPSTSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateGCPSTSAccount`: GCPSTSServiceAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `GCPIntegrationAPI.CreateGCPSTSAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateGCPSTSAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**GCPSTSServiceAccountCreateRequest**](GCPSTSServiceAccountCreateRequest.md) |  | 

### Return type

[**GCPSTSServiceAccountResponse**](GCPSTSServiceAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteGCPSTSAccount

> DeleteGCPSTSAccount(ctx, accountId).Execute()

Delete an STS enabled GCP Account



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
	accountId := "accountId_example" // string | Your GCP STS enabled service account's unique ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.GCPIntegrationAPI.DeleteGCPSTSAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.DeleteGCPSTSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Your GCP STS enabled service account&#39;s unique ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteGCPSTSAccountRequest struct via the builder pattern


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


## GetGCPSTSDelegate

> GCPSTSDelegateAccountResponse GetGCPSTSDelegate(ctx).Execute()

List delegate account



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
	resp, r, err := apiClient.GCPIntegrationAPI.GetGCPSTSDelegate(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.GetGCPSTSDelegate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGCPSTSDelegate`: GCPSTSDelegateAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `GCPIntegrationAPI.GetGCPSTSDelegate`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetGCPSTSDelegateRequest struct via the builder pattern


### Return type

[**GCPSTSDelegateAccountResponse**](GCPSTSDelegateAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListGCPSTSAccounts

> GCPSTSServiceAccountsResponse ListGCPSTSAccounts(ctx).Execute()

List all GCP STS-enabled service accounts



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
	resp, r, err := apiClient.GCPIntegrationAPI.ListGCPSTSAccounts(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.ListGCPSTSAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListGCPSTSAccounts`: GCPSTSServiceAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `GCPIntegrationAPI.ListGCPSTSAccounts`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListGCPSTSAccountsRequest struct via the builder pattern


### Return type

[**GCPSTSServiceAccountsResponse**](GCPSTSServiceAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MakeGCPSTSDelegate

> GCPSTSDelegateAccountResponse MakeGCPSTSDelegate(ctx).Body(body).Execute()

Create a Datadog GCP principal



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
	body := map[string]interface{}{ ... } // map[string]interface{} | Create a delegate service account within Datadog. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GCPIntegrationAPI.MakeGCPSTSDelegate(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.MakeGCPSTSDelegate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MakeGCPSTSDelegate`: GCPSTSDelegateAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `GCPIntegrationAPI.MakeGCPSTSDelegate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMakeGCPSTSDelegateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | **map[string]interface{}** | Create a delegate service account within Datadog. | 

### Return type

[**GCPSTSDelegateAccountResponse**](GCPSTSDelegateAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateGCPSTSAccount

> GCPSTSServiceAccountResponse UpdateGCPSTSAccount(ctx, accountId).Body(body).Execute()

Update STS Service Account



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
	accountId := "accountId_example" // string | Your GCP STS enabled service account's unique ID.
	body := *openapiclient.NewGCPSTSServiceAccountUpdateRequest() // GCPSTSServiceAccountUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GCPIntegrationAPI.UpdateGCPSTSAccount(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GCPIntegrationAPI.UpdateGCPSTSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateGCPSTSAccount`: GCPSTSServiceAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `GCPIntegrationAPI.UpdateGCPSTSAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Your GCP STS enabled service account&#39;s unique ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateGCPSTSAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**GCPSTSServiceAccountUpdateRequest**](GCPSTSServiceAccountUpdateRequest.md) |  | 

### Return type

[**GCPSTSServiceAccountResponse**](GCPSTSServiceAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

