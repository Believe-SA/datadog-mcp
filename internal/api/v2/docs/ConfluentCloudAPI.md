# \ConfluentCloudAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateConfluentAccount**](ConfluentCloudAPI.md#CreateConfluentAccount) | **Post** /api/v2/integrations/confluent-cloud/accounts | Add Confluent account
[**CreateConfluentResource**](ConfluentCloudAPI.md#CreateConfluentResource) | **Post** /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources | Add resource to Confluent account
[**DeleteConfluentAccount**](ConfluentCloudAPI.md#DeleteConfluentAccount) | **Delete** /api/v2/integrations/confluent-cloud/accounts/{account_id} | Delete Confluent account
[**DeleteConfluentResource**](ConfluentCloudAPI.md#DeleteConfluentResource) | **Delete** /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources/{resource_id} | Delete resource from Confluent account
[**GetConfluentAccount**](ConfluentCloudAPI.md#GetConfluentAccount) | **Get** /api/v2/integrations/confluent-cloud/accounts/{account_id} | Get Confluent account
[**GetConfluentResource**](ConfluentCloudAPI.md#GetConfluentResource) | **Get** /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources/{resource_id} | Get resource from Confluent account
[**ListConfluentAccount**](ConfluentCloudAPI.md#ListConfluentAccount) | **Get** /api/v2/integrations/confluent-cloud/accounts | List Confluent accounts
[**ListConfluentResource**](ConfluentCloudAPI.md#ListConfluentResource) | **Get** /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources | List Confluent Account resources
[**UpdateConfluentAccount**](ConfluentCloudAPI.md#UpdateConfluentAccount) | **Patch** /api/v2/integrations/confluent-cloud/accounts/{account_id} | Update Confluent account
[**UpdateConfluentResource**](ConfluentCloudAPI.md#UpdateConfluentResource) | **Patch** /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources/{resource_id} | Update resource in Confluent account



## CreateConfluentAccount

> ConfluentAccountResponse CreateConfluentAccount(ctx).Body(body).Execute()

Add Confluent account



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
	body := *openapiclient.NewConfluentAccountCreateRequest(*openapiclient.NewConfluentAccountCreateRequestData(*openapiclient.NewConfluentAccountCreateRequestAttributes("TESTAPIKEY123", "test-api-secret-123"), openapiclient.ConfluentAccountType("confluent-cloud-accounts"))) // ConfluentAccountCreateRequest | Confluent payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.CreateConfluentAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.CreateConfluentAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateConfluentAccount`: ConfluentAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.CreateConfluentAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateConfluentAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ConfluentAccountCreateRequest**](ConfluentAccountCreateRequest.md) | Confluent payload | 

### Return type

[**ConfluentAccountResponse**](ConfluentAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateConfluentResource

> ConfluentResourceResponse CreateConfluentResource(ctx, accountId).Body(body).Execute()

Add resource to Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.
	body := *openapiclient.NewConfluentResourceRequest(*openapiclient.NewConfluentResourceRequestData(*openapiclient.NewConfluentResourceRequestAttributes("kafka"), "resource-id-123", openapiclient.ConfluentResourceType("confluent-cloud-resources"))) // ConfluentResourceRequest | Confluent payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.CreateConfluentResource(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.CreateConfluentResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateConfluentResource`: ConfluentResourceResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.CreateConfluentResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateConfluentResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ConfluentResourceRequest**](ConfluentResourceRequest.md) | Confluent payload | 

### Return type

[**ConfluentResourceResponse**](ConfluentResourceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteConfluentAccount

> DeleteConfluentAccount(ctx, accountId).Execute()

Delete Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ConfluentCloudAPI.DeleteConfluentAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.DeleteConfluentAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteConfluentAccountRequest struct via the builder pattern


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


## DeleteConfluentResource

> DeleteConfluentResource(ctx, accountId, resourceId).Execute()

Delete resource from Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.
	resourceId := "resourceId_example" // string | Confluent Account Resource ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ConfluentCloudAPI.DeleteConfluentResource(context.Background(), accountId, resourceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.DeleteConfluentResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 
**resourceId** | **string** | Confluent Account Resource ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteConfluentResourceRequest struct via the builder pattern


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


## GetConfluentAccount

> ConfluentAccountResponse GetConfluentAccount(ctx, accountId).Execute()

Get Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.GetConfluentAccount(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.GetConfluentAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetConfluentAccount`: ConfluentAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.GetConfluentAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetConfluentAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ConfluentAccountResponse**](ConfluentAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetConfluentResource

> ConfluentResourceResponse GetConfluentResource(ctx, accountId, resourceId).Execute()

Get resource from Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.
	resourceId := "resourceId_example" // string | Confluent Account Resource ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.GetConfluentResource(context.Background(), accountId, resourceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.GetConfluentResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetConfluentResource`: ConfluentResourceResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.GetConfluentResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 
**resourceId** | **string** | Confluent Account Resource ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetConfluentResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ConfluentResourceResponse**](ConfluentResourceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListConfluentAccount

> ConfluentAccountsResponse ListConfluentAccount(ctx).Execute()

List Confluent accounts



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
	resp, r, err := apiClient.ConfluentCloudAPI.ListConfluentAccount(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.ListConfluentAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListConfluentAccount`: ConfluentAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.ListConfluentAccount`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListConfluentAccountRequest struct via the builder pattern


### Return type

[**ConfluentAccountsResponse**](ConfluentAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListConfluentResource

> ConfluentResourcesResponse ListConfluentResource(ctx, accountId).Execute()

List Confluent Account resources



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
	accountId := "accountId_example" // string | Confluent Account ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.ListConfluentResource(context.Background(), accountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.ListConfluentResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListConfluentResource`: ConfluentResourcesResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.ListConfluentResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListConfluentResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ConfluentResourcesResponse**](ConfluentResourcesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateConfluentAccount

> ConfluentAccountResponse UpdateConfluentAccount(ctx, accountId).Body(body).Execute()

Update Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.
	body := *openapiclient.NewConfluentAccountUpdateRequest(*openapiclient.NewConfluentAccountUpdateRequestData(*openapiclient.NewConfluentAccountUpdateRequestAttributes("TESTAPIKEY123", "test-api-secret-123"), openapiclient.ConfluentAccountType("confluent-cloud-accounts"))) // ConfluentAccountUpdateRequest | Confluent payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.UpdateConfluentAccount(context.Background(), accountId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.UpdateConfluentAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateConfluentAccount`: ConfluentAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.UpdateConfluentAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateConfluentAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ConfluentAccountUpdateRequest**](ConfluentAccountUpdateRequest.md) | Confluent payload | 

### Return type

[**ConfluentAccountResponse**](ConfluentAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateConfluentResource

> ConfluentResourceResponse UpdateConfluentResource(ctx, accountId, resourceId).Body(body).Execute()

Update resource in Confluent account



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
	accountId := "accountId_example" // string | Confluent Account ID.
	resourceId := "resourceId_example" // string | Confluent Account Resource ID.
	body := *openapiclient.NewConfluentResourceRequest(*openapiclient.NewConfluentResourceRequestData(*openapiclient.NewConfluentResourceRequestAttributes("kafka"), "resource-id-123", openapiclient.ConfluentResourceType("confluent-cloud-resources"))) // ConfluentResourceRequest | Confluent payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConfluentCloudAPI.UpdateConfluentResource(context.Background(), accountId, resourceId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConfluentCloudAPI.UpdateConfluentResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateConfluentResource`: ConfluentResourceResponse
	fmt.Fprintf(os.Stdout, "Response from `ConfluentCloudAPI.UpdateConfluentResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**accountId** | **string** | Confluent Account ID. | 
**resourceId** | **string** | Confluent Account Resource ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateConfluentResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**ConfluentResourceRequest**](ConfluentResourceRequest.md) | Confluent payload | 

### Return type

[**ConfluentResourceResponse**](ConfluentResourceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

