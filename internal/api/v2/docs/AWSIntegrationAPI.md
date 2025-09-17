# \AWSIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateAWSAccount**](AWSIntegrationAPI.md#CreateAWSAccount) | **Post** /api/v2/integration/aws/accounts | Create an AWS integration
[**CreateNewAWSExternalID**](AWSIntegrationAPI.md#CreateNewAWSExternalID) | **Post** /api/v2/integration/aws/generate_new_external_id | Generate a new external ID
[**DeleteAWSAccount**](AWSIntegrationAPI.md#DeleteAWSAccount) | **Delete** /api/v2/integration/aws/accounts/{aws_account_config_id} | Delete an AWS integration
[**GetAWSAccount**](AWSIntegrationAPI.md#GetAWSAccount) | **Get** /api/v2/integration/aws/accounts/{aws_account_config_id} | Get an AWS integration by config ID
[**GetAWSIntegrationIAMPermissions**](AWSIntegrationAPI.md#GetAWSIntegrationIAMPermissions) | **Get** /api/v2/integration/aws/iam_permissions | Get AWS integration IAM permissions
[**ListAWSAccounts**](AWSIntegrationAPI.md#ListAWSAccounts) | **Get** /api/v2/integration/aws/accounts | List all AWS integrations
[**ListAWSNamespaces**](AWSIntegrationAPI.md#ListAWSNamespaces) | **Get** /api/v2/integration/aws/available_namespaces | List available namespaces
[**UpdateAWSAccount**](AWSIntegrationAPI.md#UpdateAWSAccount) | **Patch** /api/v2/integration/aws/accounts/{aws_account_config_id} | Update an AWS integration



## CreateAWSAccount

> AWSAccountResponse CreateAWSAccount(ctx).Body(body).Execute()

Create an AWS integration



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
	body := *openapiclient.NewAWSAccountCreateRequest(*openapiclient.NewAWSAccountCreateRequestData(*openapiclient.NewAWSAccountCreateRequestAttributes(openapiclient.AWSAuthConfig{AWSAuthConfigKeys: openapiclient.NewAWSAuthConfigKeys("AKIAIOSFODNN7EXAMPLE")}, "123456789012", openapiclient.AWSAccountPartition("aws")), openapiclient.AWSAccountType("account"))) // AWSAccountCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AWSIntegrationAPI.CreateAWSAccount(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.CreateAWSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAWSAccount`: AWSAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.CreateAWSAccount`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAWSAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AWSAccountCreateRequest**](AWSAccountCreateRequest.md) |  | 

### Return type

[**AWSAccountResponse**](AWSAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateNewAWSExternalID

> AWSNewExternalIDResponse CreateNewAWSExternalID(ctx).Execute()

Generate a new external ID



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
	resp, r, err := apiClient.AWSIntegrationAPI.CreateNewAWSExternalID(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.CreateNewAWSExternalID``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateNewAWSExternalID`: AWSNewExternalIDResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.CreateNewAWSExternalID`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiCreateNewAWSExternalIDRequest struct via the builder pattern


### Return type

[**AWSNewExternalIDResponse**](AWSNewExternalIDResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAWSAccount

> DeleteAWSAccount(ctx, awsAccountConfigId).Execute()

Delete an AWS integration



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
	awsAccountConfigId := "awsAccountConfigId_example" // string | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AWSIntegrationAPI.DeleteAWSAccount(context.Background(), awsAccountConfigId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.DeleteAWSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**awsAccountConfigId** | **string** | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAWSAccountRequest struct via the builder pattern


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


## GetAWSAccount

> AWSAccountResponse GetAWSAccount(ctx, awsAccountConfigId).Execute()

Get an AWS integration by config ID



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
	awsAccountConfigId := "awsAccountConfigId_example" // string | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AWSIntegrationAPI.GetAWSAccount(context.Background(), awsAccountConfigId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.GetAWSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAWSAccount`: AWSAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.GetAWSAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**awsAccountConfigId** | **string** | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAWSAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AWSAccountResponse**](AWSAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAWSIntegrationIAMPermissions

> AWSIntegrationIamPermissionsResponse GetAWSIntegrationIAMPermissions(ctx).Execute()

Get AWS integration IAM permissions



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
	resp, r, err := apiClient.AWSIntegrationAPI.GetAWSIntegrationIAMPermissions(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.GetAWSIntegrationIAMPermissions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAWSIntegrationIAMPermissions`: AWSIntegrationIamPermissionsResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.GetAWSIntegrationIAMPermissions`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetAWSIntegrationIAMPermissionsRequest struct via the builder pattern


### Return type

[**AWSIntegrationIamPermissionsResponse**](AWSIntegrationIamPermissionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAWSAccounts

> AWSAccountsResponse ListAWSAccounts(ctx).AwsAccountId(awsAccountId).Execute()

List all AWS integrations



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
	awsAccountId := "123456789012" // string | Optional query parameter to filter accounts by AWS Account ID. If not provided, all accounts are returned. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AWSIntegrationAPI.ListAWSAccounts(context.Background()).AwsAccountId(awsAccountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.ListAWSAccounts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAWSAccounts`: AWSAccountsResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.ListAWSAccounts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAWSAccountsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **awsAccountId** | **string** | Optional query parameter to filter accounts by AWS Account ID. If not provided, all accounts are returned. | 

### Return type

[**AWSAccountsResponse**](AWSAccountsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAWSNamespaces

> AWSNamespacesResponse ListAWSNamespaces(ctx).Execute()

List available namespaces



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
	resp, r, err := apiClient.AWSIntegrationAPI.ListAWSNamespaces(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.ListAWSNamespaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAWSNamespaces`: AWSNamespacesResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.ListAWSNamespaces`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListAWSNamespacesRequest struct via the builder pattern


### Return type

[**AWSNamespacesResponse**](AWSNamespacesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAWSAccount

> AWSAccountResponse UpdateAWSAccount(ctx, awsAccountConfigId).Body(body).Execute()

Update an AWS integration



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
	awsAccountConfigId := "awsAccountConfigId_example" // string | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID.
	body := *openapiclient.NewAWSAccountUpdateRequest(*openapiclient.NewAWSAccountUpdateRequestData(*openapiclient.NewAWSAccountUpdateRequestAttributes("123456789012"), openapiclient.AWSAccountType("account"))) // AWSAccountUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AWSIntegrationAPI.UpdateAWSAccount(context.Background(), awsAccountConfigId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationAPI.UpdateAWSAccount``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAWSAccount`: AWSAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationAPI.UpdateAWSAccount`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**awsAccountConfigId** | **string** | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAWSAccountRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**AWSAccountUpdateRequest**](AWSAccountUpdateRequest.md) |  | 

### Return type

[**AWSAccountResponse**](AWSAccountResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

