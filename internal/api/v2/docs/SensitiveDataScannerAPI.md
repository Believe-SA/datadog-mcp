# \SensitiveDataScannerAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateScanningGroup**](SensitiveDataScannerAPI.md#CreateScanningGroup) | **Post** /api/v2/sensitive-data-scanner/config/groups | Create Scanning Group
[**CreateScanningRule**](SensitiveDataScannerAPI.md#CreateScanningRule) | **Post** /api/v2/sensitive-data-scanner/config/rules | Create Scanning Rule
[**DeleteScanningGroup**](SensitiveDataScannerAPI.md#DeleteScanningGroup) | **Delete** /api/v2/sensitive-data-scanner/config/groups/{group_id} | Delete Scanning Group
[**DeleteScanningRule**](SensitiveDataScannerAPI.md#DeleteScanningRule) | **Delete** /api/v2/sensitive-data-scanner/config/rules/{rule_id} | Delete Scanning Rule
[**ListScanningGroups**](SensitiveDataScannerAPI.md#ListScanningGroups) | **Get** /api/v2/sensitive-data-scanner/config | List Scanning Groups
[**ListStandardPatterns**](SensitiveDataScannerAPI.md#ListStandardPatterns) | **Get** /api/v2/sensitive-data-scanner/config/standard-patterns | List standard patterns
[**ReorderScanningGroups**](SensitiveDataScannerAPI.md#ReorderScanningGroups) | **Patch** /api/v2/sensitive-data-scanner/config | Reorder Groups
[**UpdateScanningGroup**](SensitiveDataScannerAPI.md#UpdateScanningGroup) | **Patch** /api/v2/sensitive-data-scanner/config/groups/{group_id} | Update Scanning Group
[**UpdateScanningRule**](SensitiveDataScannerAPI.md#UpdateScanningRule) | **Patch** /api/v2/sensitive-data-scanner/config/rules/{rule_id} | Update Scanning Rule



## CreateScanningGroup

> SensitiveDataScannerCreateGroupResponse CreateScanningGroup(ctx).Body(body).Execute()

Create Scanning Group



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
	body := *openapiclient.NewSensitiveDataScannerGroupCreateRequest() // SensitiveDataScannerGroupCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.CreateScanningGroup(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.CreateScanningGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateScanningGroup`: SensitiveDataScannerCreateGroupResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.CreateScanningGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateScanningGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SensitiveDataScannerGroupCreateRequest**](SensitiveDataScannerGroupCreateRequest.md) |  | 

### Return type

[**SensitiveDataScannerCreateGroupResponse**](SensitiveDataScannerCreateGroupResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateScanningRule

> SensitiveDataScannerCreateRuleResponse CreateScanningRule(ctx).Body(body).Execute()

Create Scanning Rule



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
	body := *openapiclient.NewSensitiveDataScannerRuleCreateRequest(*openapiclient.NewSensitiveDataScannerRuleCreate(*openapiclient.NewSensitiveDataScannerRuleAttributes(), *openapiclient.NewSensitiveDataScannerRuleRelationships(), openapiclient.SensitiveDataScannerRuleType("sensitive_data_scanner_rule")), *openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerRuleCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.CreateScanningRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.CreateScanningRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateScanningRule`: SensitiveDataScannerCreateRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.CreateScanningRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateScanningRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SensitiveDataScannerRuleCreateRequest**](SensitiveDataScannerRuleCreateRequest.md) |  | 

### Return type

[**SensitiveDataScannerCreateRuleResponse**](SensitiveDataScannerCreateRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteScanningGroup

> SensitiveDataScannerGroupDeleteResponse DeleteScanningGroup(ctx, groupId).Body(body).Execute()

Delete Scanning Group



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
	groupId := "groupId_example" // string | The ID of a group of rules.
	body := *openapiclient.NewSensitiveDataScannerGroupDeleteRequest(*openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerGroupDeleteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.DeleteScanningGroup(context.Background(), groupId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.DeleteScanningGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteScanningGroup`: SensitiveDataScannerGroupDeleteResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.DeleteScanningGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **string** | The ID of a group of rules. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScanningGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SensitiveDataScannerGroupDeleteRequest**](SensitiveDataScannerGroupDeleteRequest.md) |  | 

### Return type

[**SensitiveDataScannerGroupDeleteResponse**](SensitiveDataScannerGroupDeleteResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteScanningRule

> SensitiveDataScannerRuleDeleteResponse DeleteScanningRule(ctx, ruleId).Body(body).Execute()

Delete Scanning Rule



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
	ruleId := "ruleId_example" // string | The ID of the rule.
	body := *openapiclient.NewSensitiveDataScannerRuleDeleteRequest(*openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerRuleDeleteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.DeleteScanningRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.DeleteScanningRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteScanningRule`: SensitiveDataScannerRuleDeleteResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.DeleteScanningRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScanningRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SensitiveDataScannerRuleDeleteRequest**](SensitiveDataScannerRuleDeleteRequest.md) |  | 

### Return type

[**SensitiveDataScannerRuleDeleteResponse**](SensitiveDataScannerRuleDeleteResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListScanningGroups

> SensitiveDataScannerGetConfigResponse ListScanningGroups(ctx).Execute()

List Scanning Groups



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
	resp, r, err := apiClient.SensitiveDataScannerAPI.ListScanningGroups(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.ListScanningGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScanningGroups`: SensitiveDataScannerGetConfigResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.ListScanningGroups`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListScanningGroupsRequest struct via the builder pattern


### Return type

[**SensitiveDataScannerGetConfigResponse**](SensitiveDataScannerGetConfigResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListStandardPatterns

> SensitiveDataScannerStandardPatternsResponseData ListStandardPatterns(ctx).Execute()

List standard patterns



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
	resp, r, err := apiClient.SensitiveDataScannerAPI.ListStandardPatterns(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.ListStandardPatterns``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListStandardPatterns`: SensitiveDataScannerStandardPatternsResponseData
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.ListStandardPatterns`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListStandardPatternsRequest struct via the builder pattern


### Return type

[**SensitiveDataScannerStandardPatternsResponseData**](SensitiveDataScannerStandardPatternsResponseData.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReorderScanningGroups

> SensitiveDataScannerReorderGroupsResponse ReorderScanningGroups(ctx).Body(body).Execute()

Reorder Groups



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
	body := *openapiclient.NewSensitiveDataScannerConfigRequest(*openapiclient.NewSensitiveDataScannerReorderConfig(), *openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerConfigRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.ReorderScanningGroups(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.ReorderScanningGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReorderScanningGroups`: SensitiveDataScannerReorderGroupsResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.ReorderScanningGroups`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReorderScanningGroupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SensitiveDataScannerConfigRequest**](SensitiveDataScannerConfigRequest.md) |  | 

### Return type

[**SensitiveDataScannerReorderGroupsResponse**](SensitiveDataScannerReorderGroupsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateScanningGroup

> SensitiveDataScannerGroupUpdateResponse UpdateScanningGroup(ctx, groupId).Body(body).Execute()

Update Scanning Group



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
	groupId := "groupId_example" // string | The ID of a group of rules.
	body := *openapiclient.NewSensitiveDataScannerGroupUpdateRequest(*openapiclient.NewSensitiveDataScannerGroupUpdate(), *openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerGroupUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.UpdateScanningGroup(context.Background(), groupId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.UpdateScanningGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateScanningGroup`: SensitiveDataScannerGroupUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.UpdateScanningGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**groupId** | **string** | The ID of a group of rules. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateScanningGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SensitiveDataScannerGroupUpdateRequest**](SensitiveDataScannerGroupUpdateRequest.md) |  | 

### Return type

[**SensitiveDataScannerGroupUpdateResponse**](SensitiveDataScannerGroupUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateScanningRule

> SensitiveDataScannerRuleUpdateResponse UpdateScanningRule(ctx, ruleId).Body(body).Execute()

Update Scanning Rule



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
	ruleId := "ruleId_example" // string | The ID of the rule.
	body := *openapiclient.NewSensitiveDataScannerRuleUpdateRequest(*openapiclient.NewSensitiveDataScannerRuleUpdate(), *openapiclient.NewSensitiveDataScannerMetaVersionOnly()) // SensitiveDataScannerRuleUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SensitiveDataScannerAPI.UpdateScanningRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SensitiveDataScannerAPI.UpdateScanningRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateScanningRule`: SensitiveDataScannerRuleUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SensitiveDataScannerAPI.UpdateScanningRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateScanningRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SensitiveDataScannerRuleUpdateRequest**](SensitiveDataScannerRuleUpdateRequest.md) |  | 

### Return type

[**SensitiveDataScannerRuleUpdateResponse**](SensitiveDataScannerRuleUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

