# \CloudCostManagementAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateCostAWSCURConfig**](CloudCostManagementAPI.md#CreateCostAWSCURConfig) | **Post** /api/v2/cost/aws_cur_config | Create Cloud Cost Management AWS CUR config
[**CreateCostAzureUCConfigs**](CloudCostManagementAPI.md#CreateCostAzureUCConfigs) | **Post** /api/v2/cost/azure_uc_config | Create Cloud Cost Management Azure configs
[**CreateCostGCPUsageCostConfig**](CloudCostManagementAPI.md#CreateCostGCPUsageCostConfig) | **Post** /api/v2/cost/gcp_uc_config | Create Cloud Cost Management GCP Usage Cost config
[**DeleteBudget**](CloudCostManagementAPI.md#DeleteBudget) | **Delete** /api/v2/cost/budget/{budget_id} | Delete a budget
[**DeleteCostAWSCURConfig**](CloudCostManagementAPI.md#DeleteCostAWSCURConfig) | **Delete** /api/v2/cost/aws_cur_config/{cloud_account_id} | Delete Cloud Cost Management AWS CUR config
[**DeleteCostAzureUCConfig**](CloudCostManagementAPI.md#DeleteCostAzureUCConfig) | **Delete** /api/v2/cost/azure_uc_config/{cloud_account_id} | Delete Cloud Cost Management Azure config
[**DeleteCostGCPUsageCostConfig**](CloudCostManagementAPI.md#DeleteCostGCPUsageCostConfig) | **Delete** /api/v2/cost/gcp_uc_config/{cloud_account_id} | Delete Cloud Cost Management GCP Usage Cost config
[**DeleteCustomCostsFile**](CloudCostManagementAPI.md#DeleteCustomCostsFile) | **Delete** /api/v2/cost/custom_costs/{file_id} | Delete Custom Costs file
[**GetBudget**](CloudCostManagementAPI.md#GetBudget) | **Get** /api/v2/cost/budget/{budget_id} | Get a budget
[**GetCustomCostsFile**](CloudCostManagementAPI.md#GetCustomCostsFile) | **Get** /api/v2/cost/custom_costs/{file_id} | Get Custom Costs file
[**ListBudgets**](CloudCostManagementAPI.md#ListBudgets) | **Get** /api/v2/cost/budgets | List budgets
[**ListCostAWSCURConfigs**](CloudCostManagementAPI.md#ListCostAWSCURConfigs) | **Get** /api/v2/cost/aws_cur_config | List Cloud Cost Management AWS CUR configs
[**ListCostAzureUCConfigs**](CloudCostManagementAPI.md#ListCostAzureUCConfigs) | **Get** /api/v2/cost/azure_uc_config | List Cloud Cost Management Azure configs
[**ListCostGCPUsageCostConfigs**](CloudCostManagementAPI.md#ListCostGCPUsageCostConfigs) | **Get** /api/v2/cost/gcp_uc_config | List Cloud Cost Management GCP Usage Cost configs
[**ListCustomCostsFiles**](CloudCostManagementAPI.md#ListCustomCostsFiles) | **Get** /api/v2/cost/custom_costs | List Custom Costs files
[**UpdateCostAWSCURConfig**](CloudCostManagementAPI.md#UpdateCostAWSCURConfig) | **Patch** /api/v2/cost/aws_cur_config/{cloud_account_id} | Update Cloud Cost Management AWS CUR config
[**UpdateCostAzureUCConfigs**](CloudCostManagementAPI.md#UpdateCostAzureUCConfigs) | **Patch** /api/v2/cost/azure_uc_config/{cloud_account_id} | Update Cloud Cost Management Azure config
[**UpdateCostGCPUsageCostConfig**](CloudCostManagementAPI.md#UpdateCostGCPUsageCostConfig) | **Patch** /api/v2/cost/gcp_uc_config/{cloud_account_id} | Update Cloud Cost Management GCP Usage Cost config
[**UploadCustomCostsFile**](CloudCostManagementAPI.md#UploadCustomCostsFile) | **Put** /api/v2/cost/custom_costs | Upload Custom Costs file
[**UpsertBudget**](CloudCostManagementAPI.md#UpsertBudget) | **Put** /api/v2/cost/budget | Create or update a budget



## CreateCostAWSCURConfig

> AwsCURConfigResponse CreateCostAWSCURConfig(ctx).AwsCURConfigPostRequest(awsCURConfigPostRequest).Execute()

Create Cloud Cost Management AWS CUR config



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
	awsCURConfigPostRequest := *openapiclient.NewAwsCURConfigPostRequest(*openapiclient.NewAwsCURConfigPostData(*openapiclient.NewAwsCURConfigPostRequestAttributes("123456789123", "dd-cost-bucket", "dd-report-name", "dd-report-prefix"), openapiclient.AwsCURConfigPostRequestType("aws_cur_config_post_request"))) // AwsCURConfigPostRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.CreateCostAWSCURConfig(context.Background()).AwsCURConfigPostRequest(awsCURConfigPostRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.CreateCostAWSCURConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCostAWSCURConfig`: AwsCURConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.CreateCostAWSCURConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCostAWSCURConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **awsCURConfigPostRequest** | [**AwsCURConfigPostRequest**](AwsCURConfigPostRequest.md) |  | 

### Return type

[**AwsCURConfigResponse**](AwsCURConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCostAzureUCConfigs

> AzureUCConfigPairsResponse CreateCostAzureUCConfigs(ctx).AzureUCConfigPostRequest(azureUCConfigPostRequest).Execute()

Create Cloud Cost Management Azure configs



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
	azureUCConfigPostRequest := *openapiclient.NewAzureUCConfigPostRequest(*openapiclient.NewAzureUCConfigPostData(*openapiclient.NewAzureUCConfigPostRequestAttributes("1234abcd-1234-abcd-1234-1234abcd1234", *openapiclient.NewBillConfig("dd-actual-export", "dd-export-path", "dd-storage-account", "dd-storage-container"), *openapiclient.NewBillConfig("dd-actual-export", "dd-export-path", "dd-storage-account", "dd-storage-container"), "1234abcd-1234-abcd-1234-1234abcd1234", "/subscriptions/1234abcd-1234-abcd-1234-1234abcd1234"), openapiclient.AzureUCConfigPostRequestType("azure_uc_config_post_request"))) // AzureUCConfigPostRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.CreateCostAzureUCConfigs(context.Background()).AzureUCConfigPostRequest(azureUCConfigPostRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.CreateCostAzureUCConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCostAzureUCConfigs`: AzureUCConfigPairsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.CreateCostAzureUCConfigs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCostAzureUCConfigsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **azureUCConfigPostRequest** | [**AzureUCConfigPostRequest**](AzureUCConfigPostRequest.md) |  | 

### Return type

[**AzureUCConfigPairsResponse**](AzureUCConfigPairsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCostGCPUsageCostConfig

> GCPUsageCostConfigResponse CreateCostGCPUsageCostConfig(ctx).GCPUsageCostConfigPostRequest(gCPUsageCostConfigPostRequest).Execute()

Create Cloud Cost Management GCP Usage Cost config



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
	gCPUsageCostConfigPostRequest := *openapiclient.NewGCPUsageCostConfigPostRequest(*openapiclient.NewGCPUsageCostConfigPostData(*openapiclient.NewGCPUsageCostConfigPostRequestAttributes("123456_A123BC_12AB34", "dd-cost-bucket", "billing", "dd-cloud-cost-report", "dd-ccm-gcp-integration@my-environment.iam.gserviceaccount.com"), openapiclient.GCPUsageCostConfigPostRequestType("gcp_uc_config_post_request"))) // GCPUsageCostConfigPostRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.CreateCostGCPUsageCostConfig(context.Background()).GCPUsageCostConfigPostRequest(gCPUsageCostConfigPostRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.CreateCostGCPUsageCostConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCostGCPUsageCostConfig`: GCPUsageCostConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.CreateCostGCPUsageCostConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCostGCPUsageCostConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **gCPUsageCostConfigPostRequest** | [**GCPUsageCostConfigPostRequest**](GCPUsageCostConfigPostRequest.md) |  | 

### Return type

[**GCPUsageCostConfigResponse**](GCPUsageCostConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteBudget

> DeleteBudget(ctx, budgetId).Execute()

Delete a budget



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
	budgetId := "budgetId_example" // string | Budget id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudCostManagementAPI.DeleteBudget(context.Background(), budgetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.DeleteBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**budgetId** | **string** | Budget id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCostAWSCURConfig

> DeleteCostAWSCURConfig(ctx, cloudAccountId).Execute()

Delete Cloud Cost Management AWS CUR config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudCostManagementAPI.DeleteCostAWSCURConfig(context.Background(), cloudAccountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.DeleteCostAWSCURConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCostAWSCURConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCostAzureUCConfig

> DeleteCostAzureUCConfig(ctx, cloudAccountId).Execute()

Delete Cloud Cost Management Azure config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudCostManagementAPI.DeleteCostAzureUCConfig(context.Background(), cloudAccountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.DeleteCostAzureUCConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCostAzureUCConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCostGCPUsageCostConfig

> DeleteCostGCPUsageCostConfig(ctx, cloudAccountId).Execute()

Delete Cloud Cost Management GCP Usage Cost config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudCostManagementAPI.DeleteCostGCPUsageCostConfig(context.Background(), cloudAccountId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.DeleteCostGCPUsageCostConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCostGCPUsageCostConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCustomCostsFile

> DeleteCustomCostsFile(ctx, fileId).Execute()

Delete Custom Costs file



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
	fileId := "fileId_example" // string | File ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CloudCostManagementAPI.DeleteCustomCostsFile(context.Background(), fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.DeleteCustomCostsFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**fileId** | **string** | File ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCustomCostsFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBudget

> BudgetWithEntries GetBudget(ctx, budgetId).Execute()

Get a budget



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
	budgetId := "budgetId_example" // string | Budget id.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.GetBudget(context.Background(), budgetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.GetBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBudget`: BudgetWithEntries
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.GetBudget`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**budgetId** | **string** | Budget id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**BudgetWithEntries**](BudgetWithEntries.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCustomCostsFile

> CustomCostsFileGetResponse GetCustomCostsFile(ctx, fileId).Execute()

Get Custom Costs file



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
	fileId := "fileId_example" // string | File ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.GetCustomCostsFile(context.Background(), fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.GetCustomCostsFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCustomCostsFile`: CustomCostsFileGetResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.GetCustomCostsFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**fileId** | **string** | File ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCustomCostsFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CustomCostsFileGetResponse**](CustomCostsFileGetResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListBudgets

> BudgetArray ListBudgets(ctx).Execute()

List budgets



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
	resp, r, err := apiClient.CloudCostManagementAPI.ListBudgets(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.ListBudgets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListBudgets`: BudgetArray
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.ListBudgets`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListBudgetsRequest struct via the builder pattern


### Return type

[**BudgetArray**](BudgetArray.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCostAWSCURConfigs

> AwsCURConfigsResponse ListCostAWSCURConfigs(ctx).Execute()

List Cloud Cost Management AWS CUR configs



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
	resp, r, err := apiClient.CloudCostManagementAPI.ListCostAWSCURConfigs(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.ListCostAWSCURConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCostAWSCURConfigs`: AwsCURConfigsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.ListCostAWSCURConfigs`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCostAWSCURConfigsRequest struct via the builder pattern


### Return type

[**AwsCURConfigsResponse**](AwsCURConfigsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCostAzureUCConfigs

> AzureUCConfigsResponse ListCostAzureUCConfigs(ctx).Execute()

List Cloud Cost Management Azure configs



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
	resp, r, err := apiClient.CloudCostManagementAPI.ListCostAzureUCConfigs(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.ListCostAzureUCConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCostAzureUCConfigs`: AzureUCConfigsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.ListCostAzureUCConfigs`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCostAzureUCConfigsRequest struct via the builder pattern


### Return type

[**AzureUCConfigsResponse**](AzureUCConfigsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCostGCPUsageCostConfigs

> GCPUsageCostConfigsResponse ListCostGCPUsageCostConfigs(ctx).Execute()

List Cloud Cost Management GCP Usage Cost configs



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
	resp, r, err := apiClient.CloudCostManagementAPI.ListCostGCPUsageCostConfigs(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.ListCostGCPUsageCostConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCostGCPUsageCostConfigs`: GCPUsageCostConfigsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.ListCostGCPUsageCostConfigs`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCostGCPUsageCostConfigsRequest struct via the builder pattern


### Return type

[**GCPUsageCostConfigsResponse**](GCPUsageCostConfigsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCustomCostsFiles

> CustomCostsFileListResponse ListCustomCostsFiles(ctx).PageNumber(pageNumber).PageSize(pageSize).FilterStatus(filterStatus).Sort(sort).Execute()

List Custom Costs files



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
	pageNumber := int64(789) // int64 | Page number for pagination (optional)
	pageSize := int64(789) // int64 | Page size for pagination (optional) (default to 100)
	filterStatus := "filterStatus_example" // string | Filter by file status (optional)
	sort := "sort_example" // string | Sort key with optional descending prefix (optional) (default to "created_at")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.ListCustomCostsFiles(context.Background()).PageNumber(pageNumber).PageSize(pageSize).FilterStatus(filterStatus).Sort(sort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.ListCustomCostsFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCustomCostsFiles`: CustomCostsFileListResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.ListCustomCostsFiles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCustomCostsFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int64** | Page number for pagination | 
 **pageSize** | **int64** | Page size for pagination | [default to 100]
 **filterStatus** | **string** | Filter by file status | 
 **sort** | **string** | Sort key with optional descending prefix | [default to &quot;created_at&quot;]

### Return type

[**CustomCostsFileListResponse**](CustomCostsFileListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCostAWSCURConfig

> AwsCURConfigsResponse UpdateCostAWSCURConfig(ctx, cloudAccountId).AwsCURConfigPatchRequest(awsCURConfigPatchRequest).Execute()

Update Cloud Cost Management AWS CUR config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.
	awsCURConfigPatchRequest := *openapiclient.NewAwsCURConfigPatchRequest(*openapiclient.NewAwsCURConfigPatchData(*openapiclient.NewAwsCURConfigPatchRequestAttributes(), openapiclient.AwsCURConfigPatchRequestType("aws_cur_config_patch_request"))) // AwsCURConfigPatchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.UpdateCostAWSCURConfig(context.Background(), cloudAccountId).AwsCURConfigPatchRequest(awsCURConfigPatchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.UpdateCostAWSCURConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCostAWSCURConfig`: AwsCURConfigsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.UpdateCostAWSCURConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCostAWSCURConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **awsCURConfigPatchRequest** | [**AwsCURConfigPatchRequest**](AwsCURConfigPatchRequest.md) |  | 

### Return type

[**AwsCURConfigsResponse**](AwsCURConfigsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCostAzureUCConfigs

> AzureUCConfigPairsResponse UpdateCostAzureUCConfigs(ctx, cloudAccountId).AzureUCConfigPatchRequest(azureUCConfigPatchRequest).Execute()

Update Cloud Cost Management Azure config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.
	azureUCConfigPatchRequest := *openapiclient.NewAzureUCConfigPatchRequest(*openapiclient.NewAzureUCConfigPatchData(*openapiclient.NewAzureUCConfigPatchRequestAttributes(true), openapiclient.AzureUCConfigPatchRequestType("azure_uc_config_patch_request"))) // AzureUCConfigPatchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.UpdateCostAzureUCConfigs(context.Background(), cloudAccountId).AzureUCConfigPatchRequest(azureUCConfigPatchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.UpdateCostAzureUCConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCostAzureUCConfigs`: AzureUCConfigPairsResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.UpdateCostAzureUCConfigs`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCostAzureUCConfigsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **azureUCConfigPatchRequest** | [**AzureUCConfigPatchRequest**](AzureUCConfigPatchRequest.md) |  | 

### Return type

[**AzureUCConfigPairsResponse**](AzureUCConfigPairsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCostGCPUsageCostConfig

> GCPUsageCostConfigResponse UpdateCostGCPUsageCostConfig(ctx, cloudAccountId).GCPUsageCostConfigPatchRequest(gCPUsageCostConfigPatchRequest).Execute()

Update Cloud Cost Management GCP Usage Cost config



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
	cloudAccountId := int64(789) // int64 | Cloud Account id.
	gCPUsageCostConfigPatchRequest := *openapiclient.NewGCPUsageCostConfigPatchRequest(*openapiclient.NewGCPUsageCostConfigPatchData(*openapiclient.NewGCPUsageCostConfigPatchRequestAttributes(true), openapiclient.GCPUsageCostConfigPatchRequestType("gcp_uc_config_patch_request"))) // GCPUsageCostConfigPatchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.UpdateCostGCPUsageCostConfig(context.Background(), cloudAccountId).GCPUsageCostConfigPatchRequest(gCPUsageCostConfigPatchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.UpdateCostGCPUsageCostConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCostGCPUsageCostConfig`: GCPUsageCostConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.UpdateCostGCPUsageCostConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cloudAccountId** | **int64** | Cloud Account id. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCostGCPUsageCostConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **gCPUsageCostConfigPatchRequest** | [**GCPUsageCostConfigPatchRequest**](GCPUsageCostConfigPatchRequest.md) |  | 

### Return type

[**GCPUsageCostConfigResponse**](GCPUsageCostConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadCustomCostsFile

> CustomCostsFileUploadResponse UploadCustomCostsFile(ctx).CustomCostsFileLineItem(customCostsFileLineItem).Execute()

Upload Custom Costs file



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
	customCostsFileLineItem := []openapiclient.CustomCostsFileLineItem{*openapiclient.NewCustomCostsFileLineItem()} // []CustomCostsFileLineItem | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.UploadCustomCostsFile(context.Background()).CustomCostsFileLineItem(customCostsFileLineItem).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.UploadCustomCostsFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadCustomCostsFile`: CustomCostsFileUploadResponse
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.UploadCustomCostsFile`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUploadCustomCostsFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **customCostsFileLineItem** | [**[]CustomCostsFileLineItem**](CustomCostsFileLineItem.md) |  | 

### Return type

[**CustomCostsFileUploadResponse**](CustomCostsFileUploadResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertBudget

> BudgetWithEntries UpsertBudget(ctx).BudgetWithEntries(budgetWithEntries).Execute()

Create or update a budget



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
	budgetWithEntries := *openapiclient.NewBudgetWithEntries() // BudgetWithEntries | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CloudCostManagementAPI.UpsertBudget(context.Background()).BudgetWithEntries(budgetWithEntries).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudCostManagementAPI.UpsertBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertBudget`: BudgetWithEntries
	fmt.Fprintf(os.Stdout, "Response from `CloudCostManagementAPI.UpsertBudget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **budgetWithEntries** | [**BudgetWithEntries**](BudgetWithEntries.md) |  | 

### Return type

[**BudgetWithEntries**](BudgetWithEntries.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

