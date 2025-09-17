# \ServiceScorecardsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateScorecardOutcomesBatch**](ServiceScorecardsAPI.md#CreateScorecardOutcomesBatch) | **Post** /api/v2/scorecard/outcomes/batch | Create outcomes batch
[**CreateScorecardRule**](ServiceScorecardsAPI.md#CreateScorecardRule) | **Post** /api/v2/scorecard/rules | Create a new rule
[**DeleteScorecardRule**](ServiceScorecardsAPI.md#DeleteScorecardRule) | **Delete** /api/v2/scorecard/rules/{rule_id} | Delete a rule
[**ListScorecardOutcomes**](ServiceScorecardsAPI.md#ListScorecardOutcomes) | **Get** /api/v2/scorecard/outcomes | List all rule outcomes
[**ListScorecardRules**](ServiceScorecardsAPI.md#ListScorecardRules) | **Get** /api/v2/scorecard/rules | List all rules
[**UpdateScorecardOutcomesAsync**](ServiceScorecardsAPI.md#UpdateScorecardOutcomesAsync) | **Post** /api/v2/scorecard/outcomes | Update Scorecard outcomes asynchronously
[**UpdateScorecardRule**](ServiceScorecardsAPI.md#UpdateScorecardRule) | **Put** /api/v2/scorecard/rules/{rule_id} | Update an existing rule



## CreateScorecardOutcomesBatch

> OutcomesBatchResponse CreateScorecardOutcomesBatch(ctx).Body(body).Execute()

Create outcomes batch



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
	body := *openapiclient.NewOutcomesBatchRequest() // OutcomesBatchRequest | Set of scorecard outcomes.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceScorecardsAPI.CreateScorecardOutcomesBatch(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.CreateScorecardOutcomesBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateScorecardOutcomesBatch`: OutcomesBatchResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceScorecardsAPI.CreateScorecardOutcomesBatch`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateScorecardOutcomesBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**OutcomesBatchRequest**](OutcomesBatchRequest.md) | Set of scorecard outcomes. | 

### Return type

[**OutcomesBatchResponse**](OutcomesBatchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateScorecardRule

> CreateRuleResponse CreateScorecardRule(ctx).Body(body).Execute()

Create a new rule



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
	body := *openapiclient.NewCreateRuleRequest() // CreateRuleRequest | Rule attributes.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceScorecardsAPI.CreateScorecardRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.CreateScorecardRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateScorecardRule`: CreateRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceScorecardsAPI.CreateScorecardRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateScorecardRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateRuleRequest**](CreateRuleRequest.md) | Rule attributes. | 

### Return type

[**CreateRuleResponse**](CreateRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteScorecardRule

> DeleteScorecardRule(ctx, ruleId).Execute()

Delete a rule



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ServiceScorecardsAPI.DeleteScorecardRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.DeleteScorecardRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScorecardRuleRequest struct via the builder pattern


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


## ListScorecardOutcomes

> OutcomesResponse ListScorecardOutcomes(ctx).PageSize(pageSize).PageOffset(pageOffset).Include(include).FieldsOutcome(fieldsOutcome).FieldsRule(fieldsRule).FilterOutcomeServiceName(filterOutcomeServiceName).FilterOutcomeState(filterOutcomeState).FilterRuleEnabled(filterRuleEnabled).FilterRuleId(filterRuleId).FilterRuleName(filterRuleName).Execute()

List all rule outcomes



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
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	include := "rule" // string | Include related rule details in the response. (optional)
	fieldsOutcome := "state, service_name" // string | Return only specified values in the outcome attributes. (optional)
	fieldsRule := "name" // string | Return only specified values in the included rule details. (optional)
	filterOutcomeServiceName := "web-store" // string | Filter the outcomes on a specific service name. (optional)
	filterOutcomeState := "fail" // string | Filter the outcomes by a specific state. (optional)
	filterRuleEnabled := true // bool | Filter outcomes on whether a rule is enabled/disabled. (optional)
	filterRuleId := "f4485c79-0762-449c-96cf-c31e54a659f6" // string | Filter outcomes based on rule ID. (optional)
	filterRuleName := "SLOs Defined" // string | Filter outcomes based on rule name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceScorecardsAPI.ListScorecardOutcomes(context.Background()).PageSize(pageSize).PageOffset(pageOffset).Include(include).FieldsOutcome(fieldsOutcome).FieldsRule(fieldsRule).FilterOutcomeServiceName(filterOutcomeServiceName).FilterOutcomeState(filterOutcomeState).FilterRuleEnabled(filterRuleEnabled).FilterRuleId(filterRuleId).FilterRuleName(filterRuleName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.ListScorecardOutcomes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScorecardOutcomes`: OutcomesResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceScorecardsAPI.ListScorecardOutcomes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListScorecardOutcomesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **include** | **string** | Include related rule details in the response. | 
 **fieldsOutcome** | **string** | Return only specified values in the outcome attributes. | 
 **fieldsRule** | **string** | Return only specified values in the included rule details. | 
 **filterOutcomeServiceName** | **string** | Filter the outcomes on a specific service name. | 
 **filterOutcomeState** | **string** | Filter the outcomes by a specific state. | 
 **filterRuleEnabled** | **bool** | Filter outcomes on whether a rule is enabled/disabled. | 
 **filterRuleId** | **string** | Filter outcomes based on rule ID. | 
 **filterRuleName** | **string** | Filter outcomes based on rule name. | 

### Return type

[**OutcomesResponse**](OutcomesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListScorecardRules

> ListRulesResponse ListScorecardRules(ctx).PageSize(pageSize).PageOffset(pageOffset).Include(include).FilterRuleId(filterRuleId).FilterRuleEnabled(filterRuleEnabled).FilterRuleCustom(filterRuleCustom).FilterRuleName(filterRuleName).FilterRuleDescription(filterRuleDescription).FieldsRule(fieldsRule).FieldsScorecard(fieldsScorecard).Execute()

List all rules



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
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	include := "scorecard" // string | Include related scorecard details in the response. (optional)
	filterRuleId := "37d2f990-c885-4972-949b-8b798213a166" // string | Filter the rules on a rule ID. (optional)
	filterRuleEnabled := true // bool | Filter for enabled rules only. (optional)
	filterRuleCustom := true // bool | Filter for custom rules only. (optional)
	filterRuleName := "Code Repos Defined" // string | Filter rules on the rule name. (optional)
	filterRuleDescription := "Identifying" // string | Filter rules on the rule description. (optional)
	fieldsRule := "name, description" // string | Return only specific fields in the response for rule attributes. (optional)
	fieldsScorecard := "name" // string | Return only specific fields in the included response for scorecard attributes. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceScorecardsAPI.ListScorecardRules(context.Background()).PageSize(pageSize).PageOffset(pageOffset).Include(include).FilterRuleId(filterRuleId).FilterRuleEnabled(filterRuleEnabled).FilterRuleCustom(filterRuleCustom).FilterRuleName(filterRuleName).FilterRuleDescription(filterRuleDescription).FieldsRule(fieldsRule).FieldsScorecard(fieldsScorecard).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.ListScorecardRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScorecardRules`: ListRulesResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceScorecardsAPI.ListScorecardRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListScorecardRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **include** | **string** | Include related scorecard details in the response. | 
 **filterRuleId** | **string** | Filter the rules on a rule ID. | 
 **filterRuleEnabled** | **bool** | Filter for enabled rules only. | 
 **filterRuleCustom** | **bool** | Filter for custom rules only. | 
 **filterRuleName** | **string** | Filter rules on the rule name. | 
 **filterRuleDescription** | **string** | Filter rules on the rule description. | 
 **fieldsRule** | **string** | Return only specific fields in the response for rule attributes. | 
 **fieldsScorecard** | **string** | Return only specific fields in the included response for scorecard attributes. | 

### Return type

[**ListRulesResponse**](ListRulesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateScorecardOutcomesAsync

> UpdateScorecardOutcomesAsync(ctx).Body(body).Execute()

Update Scorecard outcomes asynchronously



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
	body := *openapiclient.NewUpdateOutcomesAsyncRequest() // UpdateOutcomesAsyncRequest | Set of scorecard outcomes.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ServiceScorecardsAPI.UpdateScorecardOutcomesAsync(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.UpdateScorecardOutcomesAsync``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateScorecardOutcomesAsyncRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**UpdateOutcomesAsyncRequest**](UpdateOutcomesAsyncRequest.md) | Set of scorecard outcomes. | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateScorecardRule

> UpdateRuleResponse UpdateScorecardRule(ctx, ruleId).Body(body).Execute()

Update an existing rule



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
	body := *openapiclient.NewUpdateRuleRequest() // UpdateRuleRequest | Rule attributes.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceScorecardsAPI.UpdateScorecardRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceScorecardsAPI.UpdateScorecardRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateScorecardRule`: UpdateRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceScorecardsAPI.UpdateScorecardRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateScorecardRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateRuleRequest**](UpdateRuleRequest.md) | Rule attributes. | 

### Return type

[**UpdateRuleResponse**](UpdateRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

