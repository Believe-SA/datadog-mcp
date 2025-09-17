# \MonitorsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateMonitorConfigPolicy**](MonitorsAPI.md#CreateMonitorConfigPolicy) | **Post** /api/v2/monitor/policy | Create a monitor configuration policy
[**CreateMonitorNotificationRule**](MonitorsAPI.md#CreateMonitorNotificationRule) | **Post** /api/v2/monitor/notification_rule | Create a monitor notification rule
[**CreateMonitorUserTemplate**](MonitorsAPI.md#CreateMonitorUserTemplate) | **Post** /api/v2/monitor/template | Create a monitor user template
[**DeleteMonitorConfigPolicy**](MonitorsAPI.md#DeleteMonitorConfigPolicy) | **Delete** /api/v2/monitor/policy/{policy_id} | Delete a monitor configuration policy
[**DeleteMonitorNotificationRule**](MonitorsAPI.md#DeleteMonitorNotificationRule) | **Delete** /api/v2/monitor/notification_rule/{rule_id} | Delete a monitor notification rule
[**DeleteMonitorUserTemplate**](MonitorsAPI.md#DeleteMonitorUserTemplate) | **Delete** /api/v2/monitor/template/{template_id} | Delete a monitor user template
[**GetMonitorConfigPolicy**](MonitorsAPI.md#GetMonitorConfigPolicy) | **Get** /api/v2/monitor/policy/{policy_id} | Get a monitor configuration policy
[**GetMonitorNotificationRule**](MonitorsAPI.md#GetMonitorNotificationRule) | **Get** /api/v2/monitor/notification_rule/{rule_id} | Get a monitor notification rule
[**GetMonitorNotificationRules**](MonitorsAPI.md#GetMonitorNotificationRules) | **Get** /api/v2/monitor/notification_rule | Get all monitor notification rules
[**GetMonitorUserTemplate**](MonitorsAPI.md#GetMonitorUserTemplate) | **Get** /api/v2/monitor/template/{template_id} | Get a monitor user template
[**ListMonitorConfigPolicies**](MonitorsAPI.md#ListMonitorConfigPolicies) | **Get** /api/v2/monitor/policy | Get all monitor configuration policies
[**ListMonitorUserTemplates**](MonitorsAPI.md#ListMonitorUserTemplates) | **Get** /api/v2/monitor/template | Get all monitor user templates
[**UpdateMonitorConfigPolicy**](MonitorsAPI.md#UpdateMonitorConfigPolicy) | **Patch** /api/v2/monitor/policy/{policy_id} | Edit a monitor configuration policy
[**UpdateMonitorNotificationRule**](MonitorsAPI.md#UpdateMonitorNotificationRule) | **Patch** /api/v2/monitor/notification_rule/{rule_id} | Update a monitor notification rule
[**UpdateMonitorUserTemplate**](MonitorsAPI.md#UpdateMonitorUserTemplate) | **Put** /api/v2/monitor/template/{template_id} | Update a monitor user template to a new version
[**ValidateExistingMonitorUserTemplate**](MonitorsAPI.md#ValidateExistingMonitorUserTemplate) | **Post** /api/v2/monitor/template/{template_id}/validate | Validate an existing monitor user template
[**ValidateMonitorUserTemplate**](MonitorsAPI.md#ValidateMonitorUserTemplate) | **Post** /api/v2/monitor/template/validate | Validate a monitor user template



## CreateMonitorConfigPolicy

> MonitorConfigPolicyResponse CreateMonitorConfigPolicy(ctx).Body(body).Execute()

Create a monitor configuration policy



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
	body := *openapiclient.NewMonitorConfigPolicyCreateRequest(*openapiclient.NewMonitorConfigPolicyCreateData(*openapiclient.NewMonitorConfigPolicyAttributeCreateRequest(*openapiclient.NewMonitorConfigPolicyTagPolicyCreateRequest("datacenter", true, []string{"ValidTagValues_example"}), openapiclient.MonitorConfigPolicyType("tag")), openapiclient.MonitorConfigPolicyResourceType("monitor-config-policy"))) // MonitorConfigPolicyCreateRequest | Create a monitor configuration policy request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.CreateMonitorConfigPolicy(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.CreateMonitorConfigPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateMonitorConfigPolicy`: MonitorConfigPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.CreateMonitorConfigPolicy`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateMonitorConfigPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MonitorConfigPolicyCreateRequest**](MonitorConfigPolicyCreateRequest.md) | Create a monitor configuration policy request body. | 

### Return type

[**MonitorConfigPolicyResponse**](MonitorConfigPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateMonitorNotificationRule

> MonitorNotificationRuleResponse CreateMonitorNotificationRule(ctx).MonitorNotificationRuleCreateRequest(monitorNotificationRuleCreateRequest).Execute()

Create a monitor notification rule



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
	monitorNotificationRuleCreateRequest := *openapiclient.NewMonitorNotificationRuleCreateRequest(*openapiclient.NewMonitorNotificationRuleCreateRequestData(*openapiclient.NewMonitorNotificationRuleAttributes("A notification rule name", []string{"Recipients_example"}))) // MonitorNotificationRuleCreateRequest | Request body to create a monitor notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.CreateMonitorNotificationRule(context.Background()).MonitorNotificationRuleCreateRequest(monitorNotificationRuleCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.CreateMonitorNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateMonitorNotificationRule`: MonitorNotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.CreateMonitorNotificationRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateMonitorNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **monitorNotificationRuleCreateRequest** | [**MonitorNotificationRuleCreateRequest**](MonitorNotificationRuleCreateRequest.md) | Request body to create a monitor notification rule. | 

### Return type

[**MonitorNotificationRuleResponse**](MonitorNotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateMonitorUserTemplate

> MonitorUserTemplateCreateResponse CreateMonitorUserTemplate(ctx).MonitorUserTemplateCreateRequest(monitorUserTemplateCreateRequest).Execute()

Create a monitor user template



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
	monitorUserTemplateCreateRequest := *openapiclient.NewMonitorUserTemplateCreateRequest(*openapiclient.NewMonitorUserTemplateCreateData(*openapiclient.NewMonitorUserTemplateRequestAttributes(map[string]interface{}{"key": interface{}(123)}, []string{"us-east1"}, "Postgres CPU Monitor"), openapiclient.MonitorUserTemplateResourceType("monitor-user-template"))) // MonitorUserTemplateCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.CreateMonitorUserTemplate(context.Background()).MonitorUserTemplateCreateRequest(monitorUserTemplateCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.CreateMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateMonitorUserTemplate`: MonitorUserTemplateCreateResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.CreateMonitorUserTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateMonitorUserTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **monitorUserTemplateCreateRequest** | [**MonitorUserTemplateCreateRequest**](MonitorUserTemplateCreateRequest.md) |  | 

### Return type

[**MonitorUserTemplateCreateResponse**](MonitorUserTemplateCreateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMonitorConfigPolicy

> DeleteMonitorConfigPolicy(ctx, policyId).Execute()

Delete a monitor configuration policy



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
	policyId := "00000000-0000-1234-0000-000000000000" // string | ID of the monitor configuration policy.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorsAPI.DeleteMonitorConfigPolicy(context.Background(), policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.DeleteMonitorConfigPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | ID of the monitor configuration policy. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMonitorConfigPolicyRequest struct via the builder pattern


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


## DeleteMonitorNotificationRule

> DeleteMonitorNotificationRule(ctx, ruleId).Execute()

Delete a monitor notification rule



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
	ruleId := "ruleId_example" // string | ID of the monitor notification rule to delete.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorsAPI.DeleteMonitorNotificationRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.DeleteMonitorNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | ID of the monitor notification rule to delete. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMonitorNotificationRuleRequest struct via the builder pattern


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


## DeleteMonitorUserTemplate

> DeleteMonitorUserTemplate(ctx, templateId).Execute()

Delete a monitor user template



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
	templateId := "templateId_example" // string | ID of the monitor user template.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorsAPI.DeleteMonitorUserTemplate(context.Background(), templateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.DeleteMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | ID of the monitor user template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMonitorUserTemplateRequest struct via the builder pattern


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


## GetMonitorConfigPolicy

> MonitorConfigPolicyResponse GetMonitorConfigPolicy(ctx, policyId).Execute()

Get a monitor configuration policy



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
	policyId := "00000000-0000-1234-0000-000000000000" // string | ID of the monitor configuration policy.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.GetMonitorConfigPolicy(context.Background(), policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.GetMonitorConfigPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonitorConfigPolicy`: MonitorConfigPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.GetMonitorConfigPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | ID of the monitor configuration policy. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMonitorConfigPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MonitorConfigPolicyResponse**](MonitorConfigPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonitorNotificationRule

> MonitorNotificationRuleResponse GetMonitorNotificationRule(ctx, ruleId).Include(include).Execute()

Get a monitor notification rule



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
	ruleId := "ruleId_example" // string | ID of the monitor notification rule to fetch.
	include := "created_by" // string | Comma-separated list of resource paths for related resources to include in the response. Supported resource path is `created_by`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.GetMonitorNotificationRule(context.Background(), ruleId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.GetMonitorNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonitorNotificationRule`: MonitorNotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.GetMonitorNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | ID of the monitor notification rule to fetch. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMonitorNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of resource paths for related resources to include in the response. Supported resource path is &#x60;created_by&#x60;. | 

### Return type

[**MonitorNotificationRuleResponse**](MonitorNotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonitorNotificationRules

> MonitorNotificationRuleListResponse GetMonitorNotificationRules(ctx).Include(include).Execute()

Get all monitor notification rules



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
	include := "created_by" // string | Comma-separated list of resource paths for related resources to include in the response. Supported resource path is `created_by`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.GetMonitorNotificationRules(context.Background()).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.GetMonitorNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonitorNotificationRules`: MonitorNotificationRuleListResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.GetMonitorNotificationRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetMonitorNotificationRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **include** | **string** | Comma-separated list of resource paths for related resources to include in the response. Supported resource path is &#x60;created_by&#x60;. | 

### Return type

[**MonitorNotificationRuleListResponse**](MonitorNotificationRuleListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonitorUserTemplate

> MonitorUserTemplateResponse GetMonitorUserTemplate(ctx, templateId).WithAllVersions(withAllVersions).Execute()

Get a monitor user template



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
	templateId := "00000000-0000-1234-0000-000000000000" // string | ID of the monitor user template.
	withAllVersions := false // bool | Whether to include all versions of the template in the response in the versions field. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.GetMonitorUserTemplate(context.Background(), templateId).WithAllVersions(withAllVersions).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.GetMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonitorUserTemplate`: MonitorUserTemplateResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.GetMonitorUserTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | ID of the monitor user template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMonitorUserTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **withAllVersions** | **bool** | Whether to include all versions of the template in the response in the versions field. | 

### Return type

[**MonitorUserTemplateResponse**](MonitorUserTemplateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMonitorConfigPolicies

> MonitorConfigPolicyListResponse ListMonitorConfigPolicies(ctx).Execute()

Get all monitor configuration policies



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
	resp, r, err := apiClient.MonitorsAPI.ListMonitorConfigPolicies(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.ListMonitorConfigPolicies``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMonitorConfigPolicies`: MonitorConfigPolicyListResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.ListMonitorConfigPolicies`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListMonitorConfigPoliciesRequest struct via the builder pattern


### Return type

[**MonitorConfigPolicyListResponse**](MonitorConfigPolicyListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMonitorUserTemplates

> MonitorUserTemplateListResponse ListMonitorUserTemplates(ctx).Execute()

Get all monitor user templates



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
	resp, r, err := apiClient.MonitorsAPI.ListMonitorUserTemplates(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.ListMonitorUserTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMonitorUserTemplates`: MonitorUserTemplateListResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.ListMonitorUserTemplates`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListMonitorUserTemplatesRequest struct via the builder pattern


### Return type

[**MonitorUserTemplateListResponse**](MonitorUserTemplateListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateMonitorConfigPolicy

> MonitorConfigPolicyResponse UpdateMonitorConfigPolicy(ctx, policyId).Body(body).Execute()

Edit a monitor configuration policy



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
	policyId := "00000000-0000-1234-0000-000000000000" // string | ID of the monitor configuration policy.
	body := *openapiclient.NewMonitorConfigPolicyEditRequest(*openapiclient.NewMonitorConfigPolicyEditData(*openapiclient.NewMonitorConfigPolicyAttributeEditRequest(*openapiclient.NewMonitorConfigPolicyTagPolicy(), openapiclient.MonitorConfigPolicyType("tag")), "00000000-0000-1234-0000-000000000000", openapiclient.MonitorConfigPolicyResourceType("monitor-config-policy"))) // MonitorConfigPolicyEditRequest | Description of the update.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.UpdateMonitorConfigPolicy(context.Background(), policyId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.UpdateMonitorConfigPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateMonitorConfigPolicy`: MonitorConfigPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.UpdateMonitorConfigPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | ID of the monitor configuration policy. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateMonitorConfigPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MonitorConfigPolicyEditRequest**](MonitorConfigPolicyEditRequest.md) | Description of the update. | 

### Return type

[**MonitorConfigPolicyResponse**](MonitorConfigPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateMonitorNotificationRule

> MonitorNotificationRuleResponse UpdateMonitorNotificationRule(ctx, ruleId).Body(body).Execute()

Update a monitor notification rule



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
	ruleId := "ruleId_example" // string | ID of the monitor notification rule to update.
	body := *openapiclient.NewMonitorNotificationRuleUpdateRequest(*openapiclient.NewMonitorNotificationRuleUpdateRequestData(*openapiclient.NewMonitorNotificationRuleAttributes("A notification rule name", []string{"Recipients_example"}), "00000000-0000-1234-0000-000000000000")) // MonitorNotificationRuleUpdateRequest | Request body to update the monitor notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.UpdateMonitorNotificationRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.UpdateMonitorNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateMonitorNotificationRule`: MonitorNotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.UpdateMonitorNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | ID of the monitor notification rule to update. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateMonitorNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MonitorNotificationRuleUpdateRequest**](MonitorNotificationRuleUpdateRequest.md) | Request body to update the monitor notification rule. | 

### Return type

[**MonitorNotificationRuleResponse**](MonitorNotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateMonitorUserTemplate

> MonitorUserTemplateResponse UpdateMonitorUserTemplate(ctx, templateId).MonitorUserTemplateUpdateRequest(monitorUserTemplateUpdateRequest).Execute()

Update a monitor user template to a new version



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
	templateId := "templateId_example" // string | ID of the monitor user template.
	monitorUserTemplateUpdateRequest := *openapiclient.NewMonitorUserTemplateUpdateRequest(*openapiclient.NewMonitorUserTemplateUpdateData(*openapiclient.NewMonitorUserTemplateRequestAttributes(map[string]interface{}{"key": interface{}(123)}, []string{"us-east1"}, "Postgres CPU Monitor"), "00000000-0000-1234-0000-000000000000", openapiclient.MonitorUserTemplateResourceType("monitor-user-template"))) // MonitorUserTemplateUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorsAPI.UpdateMonitorUserTemplate(context.Background(), templateId).MonitorUserTemplateUpdateRequest(monitorUserTemplateUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.UpdateMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateMonitorUserTemplate`: MonitorUserTemplateResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorsAPI.UpdateMonitorUserTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | ID of the monitor user template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateMonitorUserTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **monitorUserTemplateUpdateRequest** | [**MonitorUserTemplateUpdateRequest**](MonitorUserTemplateUpdateRequest.md) |  | 

### Return type

[**MonitorUserTemplateResponse**](MonitorUserTemplateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateExistingMonitorUserTemplate

> ValidateExistingMonitorUserTemplate(ctx, templateId).MonitorUserTemplateUpdateRequest(monitorUserTemplateUpdateRequest).Execute()

Validate an existing monitor user template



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
	templateId := "00000000-0000-1234-0000-000000000000" // string | ID of the monitor user template.
	monitorUserTemplateUpdateRequest := *openapiclient.NewMonitorUserTemplateUpdateRequest(*openapiclient.NewMonitorUserTemplateUpdateData(*openapiclient.NewMonitorUserTemplateRequestAttributes(map[string]interface{}{"key": interface{}(123)}, []string{"us-east1"}, "Postgres CPU Monitor"), "00000000-0000-1234-0000-000000000000", openapiclient.MonitorUserTemplateResourceType("monitor-user-template"))) // MonitorUserTemplateUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorsAPI.ValidateExistingMonitorUserTemplate(context.Background(), templateId).MonitorUserTemplateUpdateRequest(monitorUserTemplateUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.ValidateExistingMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | ID of the monitor user template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiValidateExistingMonitorUserTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **monitorUserTemplateUpdateRequest** | [**MonitorUserTemplateUpdateRequest**](MonitorUserTemplateUpdateRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateMonitorUserTemplate

> ValidateMonitorUserTemplate(ctx).MonitorUserTemplateCreateRequest(monitorUserTemplateCreateRequest).Execute()

Validate a monitor user template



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
	monitorUserTemplateCreateRequest := *openapiclient.NewMonitorUserTemplateCreateRequest(*openapiclient.NewMonitorUserTemplateCreateData(*openapiclient.NewMonitorUserTemplateRequestAttributes(map[string]interface{}{"key": interface{}(123)}, []string{"us-east1"}, "Postgres CPU Monitor"), openapiclient.MonitorUserTemplateResourceType("monitor-user-template"))) // MonitorUserTemplateCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorsAPI.ValidateMonitorUserTemplate(context.Background()).MonitorUserTemplateCreateRequest(monitorUserTemplateCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsAPI.ValidateMonitorUserTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiValidateMonitorUserTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **monitorUserTemplateCreateRequest** | [**MonitorUserTemplateCreateRequest**](MonitorUserTemplateCreateRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

