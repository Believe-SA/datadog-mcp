# \OktaIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOktaAccount**](OktaIntegrationAPI.md#CreateOktaAccount) | **Post** /api/v2/integrations/okta/accounts | Add Okta account
[**DeleteOktaAccount**](OktaIntegrationAPI.md#DeleteOktaAccount) | **Delete** /api/v2/integrations/okta/accounts/{account_id} | Delete Okta account
[**GetOktaAccount**](OktaIntegrationAPI.md#GetOktaAccount) | **Get** /api/v2/integrations/okta/accounts/{account_id} | Get Okta account
[**ListOktaAccounts**](OktaIntegrationAPI.md#ListOktaAccounts) | **Get** /api/v2/integrations/okta/accounts | List Okta accounts
[**UpdateOktaAccount**](OktaIntegrationAPI.md#UpdateOktaAccount) | **Patch** /api/v2/integrations/okta/accounts/{account_id} | Update Okta account



## CreateOktaAccount

> OktaAccountResponse CreateOktaAccount(ctx).Body(body).Execute()

Add Okta account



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
	body := *openapiclient.NewOktaAccountRequest(*openapiclient.NewOktaAccount(*openapiclient.NewOktaAccountAttributes("oauth", "https://example.okta.com/", "Okta-Prod"), openapiclient.OktaAccountType("okta-accounts"))) // OktaAccountRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OktaIntegrationAPI.CreateOktaAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OktaIntegrationAPI.CreateOktaAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOktaAccount`: OktaAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `OktaIntegrationAPI.CreateOktaAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOktaAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**OktaAccountRequest**](OktaAccountRequest.md) |  | 

### Return type

[**OktaAccountResponse**](OktaAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteOktaAccount

> DeleteOktaAccount(ctx, accountId).Execute()

Delete Okta account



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
	r, err := apiClient.OktaIntegrationAPI.DeleteOktaAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OktaIntegrationAPI.DeleteOktaAccount``: %v\n", err)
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

Other parameters are passed through a pointer to a apiDeleteOktaAccountRequest struct via the builder pattern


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


## GetOktaAccount

> OktaAccountResponse GetOktaAccount(ctx, accountId).Execute()

Get Okta account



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
	resp, r, err := apiClient.OktaIntegrationAPI.GetOktaAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OktaIntegrationAPI.GetOktaAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOktaAccount`: OktaAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `OktaIntegrationAPI.GetOktaAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOktaAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OktaAccountResponse**](OktaAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOktaAccounts

> OktaAccountsResponse ListOktaAccounts(ctx).Execute()

List Okta accounts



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
	resp, r, err := apiClient.OktaIntegrationAPI.ListOktaAccounts(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OktaIntegrationAPI.ListOktaAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOktaAccounts`: OktaAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `OktaIntegrationAPI.ListOktaAccounts`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListOktaAccountsRequest struct via the builder pattern


### Return type

[**OktaAccountsResponse**](OktaAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOktaAccount

> OktaAccountResponse UpdateOktaAccount(ctx, accountId).Body(body).Execute()

Update Okta account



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
	body := *openapiclient.NewOktaAccountUpdateRequest(*openapiclient.NewOktaAccountUpdateRequestData()) // OktaAccountUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OktaIntegrationAPI.UpdateOktaAccount(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OktaIntegrationAPI.UpdateOktaAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOktaAccount`: OktaAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `OktaIntegrationAPI.UpdateOktaAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOktaAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**OktaAccountUpdateRequest**](OktaAccountUpdateRequest.md) |  | 

### Return type

[**OktaAccountResponse**](OktaAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

