# \FastlyIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateFastlyAccount**](FastlyIntegrationAPI.md#CreateFastlyAccount) | **Post** /api/v2/integrations/fastly/accounts | Add Fastly account
[**CreateFastlyService**](FastlyIntegrationAPI.md#CreateFastlyService) | **Post** /api/v2/integrations/fastly/accounts/{account_id}/services | Add Fastly service
[**DeleteFastlyAccount**](FastlyIntegrationAPI.md#DeleteFastlyAccount) | **Delete** /api/v2/integrations/fastly/accounts/{account_id} | Delete Fastly account
[**DeleteFastlyService**](FastlyIntegrationAPI.md#DeleteFastlyService) | **Delete** /api/v2/integrations/fastly/accounts/{account_id}/services/{service_id} | Delete Fastly service
[**GetFastlyAccount**](FastlyIntegrationAPI.md#GetFastlyAccount) | **Get** /api/v2/integrations/fastly/accounts/{account_id} | Get Fastly account
[**GetFastlyService**](FastlyIntegrationAPI.md#GetFastlyService) | **Get** /api/v2/integrations/fastly/accounts/{account_id}/services/{service_id} | Get Fastly service
[**ListFastlyAccounts**](FastlyIntegrationAPI.md#ListFastlyAccounts) | **Get** /api/v2/integrations/fastly/accounts | List Fastly accounts
[**ListFastlyServices**](FastlyIntegrationAPI.md#ListFastlyServices) | **Get** /api/v2/integrations/fastly/accounts/{account_id}/services | List Fastly services
[**UpdateFastlyAccount**](FastlyIntegrationAPI.md#UpdateFastlyAccount) | **Patch** /api/v2/integrations/fastly/accounts/{account_id} | Update Fastly account
[**UpdateFastlyService**](FastlyIntegrationAPI.md#UpdateFastlyService) | **Patch** /api/v2/integrations/fastly/accounts/{account_id}/services/{service_id} | Update Fastly service



## CreateFastlyAccount

> FastlyAccountResponse CreateFastlyAccount(ctx).Body(body).Execute()

Add Fastly account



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
	body := *openapiclient.NewFastlyAccountCreateRequest(*openapiclient.NewFastlyAccountCreateRequestData(*openapiclient.NewFastlyAccountCreateRequestAttributes("ABCDEFG123", "test-name"), openapiclient.FastlyAccountType("fastly-accounts"))) // FastlyAccountCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.CreateFastlyAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.CreateFastlyAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateFastlyAccount`: FastlyAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.CreateFastlyAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateFastlyAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**FastlyAccountCreateRequest**](FastlyAccountCreateRequest.md) |  | 

### Return type

[**FastlyAccountResponse**](FastlyAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateFastlyService

> FastlyServiceResponse CreateFastlyService(ctx, accountId).Body(body).Execute()

Add Fastly service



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
	accountId := "accountId_example" // string | Fastly Account id.
	body := *openapiclient.NewFastlyServiceRequest(*openapiclient.NewFastlyServiceData("abc123", openapiclient.FastlyServiceType("fastly-services"))) // FastlyServiceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.CreateFastlyService(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.CreateFastlyService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateFastlyService`: FastlyServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.CreateFastlyService`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateFastlyServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**FastlyServiceRequest**](FastlyServiceRequest.md) |  | 

### Return type

[**FastlyServiceResponse**](FastlyServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteFastlyAccount

> DeleteFastlyAccount(ctx, accountId).Execute()

Delete Fastly account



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
	accountId := "accountId_example" // string | Fastly Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.FastlyIntegrationAPI.DeleteFastlyAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.DeleteFastlyAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFastlyAccountRequest struct via the builder pattern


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


## DeleteFastlyService

> DeleteFastlyService(ctx, accountId, serviceId).Execute()

Delete Fastly service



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
	accountId := "accountId_example" // string | Fastly Account id.
	serviceId := "serviceId_example" // string | Fastly Service ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.FastlyIntegrationAPI.DeleteFastlyService(context.Background(), accountId, serviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.DeleteFastlyService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 
**serviceId** | **string** | Fastly Service ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFastlyServiceRequest struct via the builder pattern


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


## GetFastlyAccount

> FastlyAccountResponse GetFastlyAccount(ctx, accountId).Execute()

Get Fastly account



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
	accountId := "accountId_example" // string | Fastly Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.GetFastlyAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.GetFastlyAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFastlyAccount`: FastlyAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.GetFastlyAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFastlyAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**FastlyAccountResponse**](FastlyAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFastlyService

> FastlyServiceResponse GetFastlyService(ctx, accountId, serviceId).Execute()

Get Fastly service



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
	accountId := "accountId_example" // string | Fastly Account id.
	serviceId := "serviceId_example" // string | Fastly Service ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.GetFastlyService(context.Background(), accountId, serviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.GetFastlyService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFastlyService`: FastlyServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.GetFastlyService`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 
**serviceId** | **string** | Fastly Service ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFastlyServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**FastlyServiceResponse**](FastlyServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFastlyAccounts

> FastlyAccountsResponse ListFastlyAccounts(ctx).Execute()

List Fastly accounts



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
	resp, r, err := apiClient.FastlyIntegrationAPI.ListFastlyAccounts(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.ListFastlyAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFastlyAccounts`: FastlyAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.ListFastlyAccounts`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListFastlyAccountsRequest struct via the builder pattern


### Return type

[**FastlyAccountsResponse**](FastlyAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFastlyServices

> FastlyServicesResponse ListFastlyServices(ctx, accountId).Execute()

List Fastly services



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
	accountId := "accountId_example" // string | Fastly Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.ListFastlyServices(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.ListFastlyServices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFastlyServices`: FastlyServicesResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.ListFastlyServices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListFastlyServicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**FastlyServicesResponse**](FastlyServicesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateFastlyAccount

> FastlyAccountResponse UpdateFastlyAccount(ctx, accountId).Body(body).Execute()

Update Fastly account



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
	accountId := "accountId_example" // string | Fastly Account id.
	body := *openapiclient.NewFastlyAccountUpdateRequest(*openapiclient.NewFastlyAccountUpdateRequestData()) // FastlyAccountUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.UpdateFastlyAccount(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.UpdateFastlyAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateFastlyAccount`: FastlyAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.UpdateFastlyAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateFastlyAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**FastlyAccountUpdateRequest**](FastlyAccountUpdateRequest.md) |  | 

### Return type

[**FastlyAccountResponse**](FastlyAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateFastlyService

> FastlyServiceResponse UpdateFastlyService(ctx, accountId, serviceId).Body(body).Execute()

Update Fastly service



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
	accountId := "accountId_example" // string | Fastly Account id.
	serviceId := "serviceId_example" // string | Fastly Service ID.
	body := *openapiclient.NewFastlyServiceRequest(*openapiclient.NewFastlyServiceData("abc123", openapiclient.FastlyServiceType("fastly-services"))) // FastlyServiceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FastlyIntegrationAPI.UpdateFastlyService(context.Background(), accountId, serviceId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FastlyIntegrationAPI.UpdateFastlyService``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateFastlyService`: FastlyServiceResponse
	fmt.Fprintf(os.Stdout, "Response from `FastlyIntegrationAPI.UpdateFastlyService`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Fastly Account id. | 
**serviceId** | **string** | Fastly Service ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateFastlyServiceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**FastlyServiceRequest**](FastlyServiceRequest.md) |  | 

### Return type

[**FastlyServiceResponse**](FastlyServiceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

