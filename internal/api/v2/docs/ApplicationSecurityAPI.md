# \ApplicationSecurityAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateApplicationSecurityWafCustomRule**](ApplicationSecurityAPI.md#CreateApplicationSecurityWafCustomRule) | **Post** /api/v2/remote_config/products/asm/waf/custom_rules | Create a WAF custom rule
[**CreateApplicationSecurityWafExclusionFilter**](ApplicationSecurityAPI.md#CreateApplicationSecurityWafExclusionFilter) | **Post** /api/v2/remote_config/products/asm/waf/exclusion_filters | Create a WAF exclusion filter
[**DeleteApplicationSecurityWafCustomRule**](ApplicationSecurityAPI.md#DeleteApplicationSecurityWafCustomRule) | **Delete** /api/v2/remote_config/products/asm/waf/custom_rules/{custom_rule_id} | Delete a WAF Custom Rule
[**DeleteApplicationSecurityWafExclusionFilter**](ApplicationSecurityAPI.md#DeleteApplicationSecurityWafExclusionFilter) | **Delete** /api/v2/remote_config/products/asm/waf/exclusion_filters/{exclusion_filter_id} | Delete a WAF exclusion filter
[**GetApplicationSecurityWafCustomRule**](ApplicationSecurityAPI.md#GetApplicationSecurityWafCustomRule) | **Get** /api/v2/remote_config/products/asm/waf/custom_rules/{custom_rule_id} | Get a WAF custom rule
[**GetApplicationSecurityWafExclusionFilter**](ApplicationSecurityAPI.md#GetApplicationSecurityWafExclusionFilter) | **Get** /api/v2/remote_config/products/asm/waf/exclusion_filters/{exclusion_filter_id} | Get a WAF exclusion filter
[**ListApplicationSecurityWAFCustomRules**](ApplicationSecurityAPI.md#ListApplicationSecurityWAFCustomRules) | **Get** /api/v2/remote_config/products/asm/waf/custom_rules | List all WAF custom rules
[**ListApplicationSecurityWafExclusionFilters**](ApplicationSecurityAPI.md#ListApplicationSecurityWafExclusionFilters) | **Get** /api/v2/remote_config/products/asm/waf/exclusion_filters | List all WAF exclusion filters
[**UpdateApplicationSecurityWafCustomRule**](ApplicationSecurityAPI.md#UpdateApplicationSecurityWafCustomRule) | **Put** /api/v2/remote_config/products/asm/waf/custom_rules/{custom_rule_id} | Update a WAF Custom Rule
[**UpdateApplicationSecurityWafExclusionFilter**](ApplicationSecurityAPI.md#UpdateApplicationSecurityWafExclusionFilter) | **Put** /api/v2/remote_config/products/asm/waf/exclusion_filters/{exclusion_filter_id} | Update a WAF exclusion filter



## CreateApplicationSecurityWafCustomRule

> ApplicationSecurityWafCustomRuleResponse CreateApplicationSecurityWafCustomRule(ctx).Body(body).Execute()

Create a WAF custom rule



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
	body := *openapiclient.NewApplicationSecurityWafCustomRuleCreateRequest(*openapiclient.NewApplicationSecurityWafCustomRuleCreateData(*openapiclient.NewApplicationSecurityWafCustomRuleCreateAttributes(false, []openapiclient.ApplicationSecurityWafCustomRuleCondition{*openapiclient.NewApplicationSecurityWafCustomRuleCondition(openapiclient.ApplicationSecurityWafCustomRuleConditionOperator("match_regex"), *openapiclient.NewApplicationSecurityWafCustomRuleConditionParameters([]openapiclient.ApplicationSecurityWafCustomRuleConditionInput{*openapiclient.NewApplicationSecurityWafCustomRuleConditionInput(openapiclient.ApplicationSecurityWafCustomRuleConditionInputAddress("server.db.statement"))}))}, false, "Block request from a bad useragent", *openapiclient.NewApplicationSecurityWafCustomRuleTags(openapiclient.ApplicationSecurityWafCustomRuleTagsCategory("attack_attempt"), "users.login.success")), openapiclient.ApplicationSecurityWafCustomRuleType("custom_rule"))) // ApplicationSecurityWafCustomRuleCreateRequest | The definition of the new WAF Custom Rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.CreateApplicationSecurityWafCustomRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.CreateApplicationSecurityWafCustomRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateApplicationSecurityWafCustomRule`: ApplicationSecurityWafCustomRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.CreateApplicationSecurityWafCustomRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateApplicationSecurityWafCustomRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ApplicationSecurityWafCustomRuleCreateRequest**](ApplicationSecurityWafCustomRuleCreateRequest.md) | The definition of the new WAF Custom Rule. | 

### Return type

[**ApplicationSecurityWafCustomRuleResponse**](ApplicationSecurityWafCustomRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateApplicationSecurityWafExclusionFilter

> ApplicationSecurityWafExclusionFilterResponse CreateApplicationSecurityWafExclusionFilter(ctx).Body(body).Execute()

Create a WAF exclusion filter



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
	body := *openapiclient.NewApplicationSecurityWafExclusionFilterCreateRequest(*openapiclient.NewApplicationSecurityWafExclusionFilterCreateData(*openapiclient.NewApplicationSecurityWafExclusionFilterCreateAttributes("Exclude false positives on a path", true), openapiclient.ApplicationSecurityWafExclusionFilterType("exclusion_filter"))) // ApplicationSecurityWafExclusionFilterCreateRequest | The definition of the new WAF exclusion filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.CreateApplicationSecurityWafExclusionFilter(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.CreateApplicationSecurityWafExclusionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateApplicationSecurityWafExclusionFilter`: ApplicationSecurityWafExclusionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.CreateApplicationSecurityWafExclusionFilter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateApplicationSecurityWafExclusionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ApplicationSecurityWafExclusionFilterCreateRequest**](ApplicationSecurityWafExclusionFilterCreateRequest.md) | The definition of the new WAF exclusion filter. | 

### Return type

[**ApplicationSecurityWafExclusionFilterResponse**](ApplicationSecurityWafExclusionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteApplicationSecurityWafCustomRule

> DeleteApplicationSecurityWafCustomRule(ctx, customRuleId).Execute()

Delete a WAF Custom Rule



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
	customRuleId := "3b5-v82-ns6" // string | The ID of the custom rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ApplicationSecurityAPI.DeleteApplicationSecurityWafCustomRule(context.Background(), customRuleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.DeleteApplicationSecurityWafCustomRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customRuleId** | **string** | The ID of the custom rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteApplicationSecurityWafCustomRuleRequest struct via the builder pattern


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


## DeleteApplicationSecurityWafExclusionFilter

> DeleteApplicationSecurityWafExclusionFilter(ctx, exclusionFilterId).Execute()

Delete a WAF exclusion filter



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
	exclusionFilterId := "3b5-v82-ns6" // string | The identifier of the WAF exclusion filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ApplicationSecurityAPI.DeleteApplicationSecurityWafExclusionFilter(context.Background(), exclusionFilterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.DeleteApplicationSecurityWafExclusionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**exclusionFilterId** | **string** | The identifier of the WAF exclusion filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteApplicationSecurityWafExclusionFilterRequest struct via the builder pattern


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


## GetApplicationSecurityWafCustomRule

> ApplicationSecurityWafCustomRuleResponse GetApplicationSecurityWafCustomRule(ctx, customRuleId).Execute()

Get a WAF custom rule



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
	customRuleId := "3b5-v82-ns6" // string | The ID of the custom rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.GetApplicationSecurityWafCustomRule(context.Background(), customRuleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.GetApplicationSecurityWafCustomRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationSecurityWafCustomRule`: ApplicationSecurityWafCustomRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.GetApplicationSecurityWafCustomRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customRuleId** | **string** | The ID of the custom rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationSecurityWafCustomRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ApplicationSecurityWafCustomRuleResponse**](ApplicationSecurityWafCustomRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApplicationSecurityWafExclusionFilter

> ApplicationSecurityWafExclusionFilterResponse GetApplicationSecurityWafExclusionFilter(ctx, exclusionFilterId).Execute()

Get a WAF exclusion filter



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
	exclusionFilterId := "3b5-v82-ns6" // string | The identifier of the WAF exclusion filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.GetApplicationSecurityWafExclusionFilter(context.Background(), exclusionFilterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.GetApplicationSecurityWafExclusionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApplicationSecurityWafExclusionFilter`: ApplicationSecurityWafExclusionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.GetApplicationSecurityWafExclusionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**exclusionFilterId** | **string** | The identifier of the WAF exclusion filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApplicationSecurityWafExclusionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ApplicationSecurityWafExclusionFilterResponse**](ApplicationSecurityWafExclusionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApplicationSecurityWAFCustomRules

> ApplicationSecurityWafCustomRuleListResponse ListApplicationSecurityWAFCustomRules(ctx).Execute()

List all WAF custom rules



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
	resp, r, err := apiClient.ApplicationSecurityAPI.ListApplicationSecurityWAFCustomRules(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.ListApplicationSecurityWAFCustomRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApplicationSecurityWAFCustomRules`: ApplicationSecurityWafCustomRuleListResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.ListApplicationSecurityWAFCustomRules`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListApplicationSecurityWAFCustomRulesRequest struct via the builder pattern


### Return type

[**ApplicationSecurityWafCustomRuleListResponse**](ApplicationSecurityWafCustomRuleListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApplicationSecurityWafExclusionFilters

> ApplicationSecurityWafExclusionFiltersResponse ListApplicationSecurityWafExclusionFilters(ctx).Execute()

List all WAF exclusion filters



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
	resp, r, err := apiClient.ApplicationSecurityAPI.ListApplicationSecurityWafExclusionFilters(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.ListApplicationSecurityWafExclusionFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApplicationSecurityWafExclusionFilters`: ApplicationSecurityWafExclusionFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.ListApplicationSecurityWafExclusionFilters`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListApplicationSecurityWafExclusionFiltersRequest struct via the builder pattern


### Return type

[**ApplicationSecurityWafExclusionFiltersResponse**](ApplicationSecurityWafExclusionFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateApplicationSecurityWafCustomRule

> ApplicationSecurityWafCustomRuleResponse UpdateApplicationSecurityWafCustomRule(ctx, customRuleId).Body(body).Execute()

Update a WAF Custom Rule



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
	customRuleId := "3b5-v82-ns6" // string | The ID of the custom rule.
	body := *openapiclient.NewApplicationSecurityWafCustomRuleUpdateRequest(*openapiclient.NewApplicationSecurityWafCustomRuleUpdateData(*openapiclient.NewApplicationSecurityWafCustomRuleUpdateAttributes(false, []openapiclient.ApplicationSecurityWafCustomRuleCondition{*openapiclient.NewApplicationSecurityWafCustomRuleCondition(openapiclient.ApplicationSecurityWafCustomRuleConditionOperator("match_regex"), *openapiclient.NewApplicationSecurityWafCustomRuleConditionParameters([]openapiclient.ApplicationSecurityWafCustomRuleConditionInput{*openapiclient.NewApplicationSecurityWafCustomRuleConditionInput(openapiclient.ApplicationSecurityWafCustomRuleConditionInputAddress("server.db.statement"))}))}, false, "Block request from bad useragent", *openapiclient.NewApplicationSecurityWafCustomRuleTags(openapiclient.ApplicationSecurityWafCustomRuleTagsCategory("attack_attempt"), "users.login.success")), openapiclient.ApplicationSecurityWafCustomRuleType("custom_rule"))) // ApplicationSecurityWafCustomRuleUpdateRequest | New definition of the WAF Custom Rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.UpdateApplicationSecurityWafCustomRule(context.Background(), customRuleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.UpdateApplicationSecurityWafCustomRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateApplicationSecurityWafCustomRule`: ApplicationSecurityWafCustomRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.UpdateApplicationSecurityWafCustomRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customRuleId** | **string** | The ID of the custom rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateApplicationSecurityWafCustomRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ApplicationSecurityWafCustomRuleUpdateRequest**](ApplicationSecurityWafCustomRuleUpdateRequest.md) | New definition of the WAF Custom Rule. | 

### Return type

[**ApplicationSecurityWafCustomRuleResponse**](ApplicationSecurityWafCustomRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateApplicationSecurityWafExclusionFilter

> ApplicationSecurityWafExclusionFilterResponse UpdateApplicationSecurityWafExclusionFilter(ctx, exclusionFilterId).Body(body).Execute()

Update a WAF exclusion filter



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
	exclusionFilterId := "3b5-v82-ns6" // string | The identifier of the WAF exclusion filter.
	body := *openapiclient.NewApplicationSecurityWafExclusionFilterUpdateRequest(*openapiclient.NewApplicationSecurityWafExclusionFilterUpdateData(*openapiclient.NewApplicationSecurityWafExclusionFilterUpdateAttributes("Exclude false positives on a path", true), openapiclient.ApplicationSecurityWafExclusionFilterType("exclusion_filter"))) // ApplicationSecurityWafExclusionFilterUpdateRequest | The exclusion filter to update.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApplicationSecurityAPI.UpdateApplicationSecurityWafExclusionFilter(context.Background(), exclusionFilterId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityAPI.UpdateApplicationSecurityWafExclusionFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateApplicationSecurityWafExclusionFilter`: ApplicationSecurityWafExclusionFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityAPI.UpdateApplicationSecurityWafExclusionFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**exclusionFilterId** | **string** | The identifier of the WAF exclusion filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateApplicationSecurityWafExclusionFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ApplicationSecurityWafExclusionFilterUpdateRequest**](ApplicationSecurityWafExclusionFilterUpdateRequest.md) | The exclusion filter to update. | 

### Return type

[**ApplicationSecurityWafExclusionFilterResponse**](ApplicationSecurityWafExclusionFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

