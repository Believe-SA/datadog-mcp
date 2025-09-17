# \CSMThreatsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateCSMThreatsAgentPolicy**](CSMThreatsAPI.md#CreateCSMThreatsAgentPolicy) | **Post** /api/v2/remote_config/products/cws/policy | Create a Workload Protection policy
[**CreateCSMThreatsAgentRule**](CSMThreatsAPI.md#CreateCSMThreatsAgentRule) | **Post** /api/v2/remote_config/products/cws/agent_rules | Create a Workload Protection agent rule
[**CreateCloudWorkloadSecurityAgentRule**](CSMThreatsAPI.md#CreateCloudWorkloadSecurityAgentRule) | **Post** /api/v2/security_monitoring/cloud_workload_security/agent_rules | Create a Workload Protection agent rule (US1-FED)
[**DeleteCSMThreatsAgentPolicy**](CSMThreatsAPI.md#DeleteCSMThreatsAgentPolicy) | **Delete** /api/v2/remote_config/products/cws/policy/{policy_id} | Delete a Workload Protection policy
[**DeleteCSMThreatsAgentRule**](CSMThreatsAPI.md#DeleteCSMThreatsAgentRule) | **Delete** /api/v2/remote_config/products/cws/agent_rules/{agent_rule_id} | Delete a Workload Protection agent rule
[**DeleteCloudWorkloadSecurityAgentRule**](CSMThreatsAPI.md#DeleteCloudWorkloadSecurityAgentRule) | **Delete** /api/v2/security_monitoring/cloud_workload_security/agent_rules/{agent_rule_id} | Delete a Workload Protection agent rule (US1-FED)
[**DownloadCSMThreatsPolicy**](CSMThreatsAPI.md#DownloadCSMThreatsPolicy) | **Get** /api/v2/remote_config/products/cws/policy/download | Download the Workload Protection policy
[**DownloadCloudWorkloadPolicyFile**](CSMThreatsAPI.md#DownloadCloudWorkloadPolicyFile) | **Get** /api/v2/security/cloud_workload/policy/download | Download the Workload Protection policy (US1-FED)
[**GetCSMThreatsAgentPolicy**](CSMThreatsAPI.md#GetCSMThreatsAgentPolicy) | **Get** /api/v2/remote_config/products/cws/policy/{policy_id} | Get a Workload Protection policy
[**GetCSMThreatsAgentRule**](CSMThreatsAPI.md#GetCSMThreatsAgentRule) | **Get** /api/v2/remote_config/products/cws/agent_rules/{agent_rule_id} | Get a Workload Protection agent rule
[**GetCloudWorkloadSecurityAgentRule**](CSMThreatsAPI.md#GetCloudWorkloadSecurityAgentRule) | **Get** /api/v2/security_monitoring/cloud_workload_security/agent_rules/{agent_rule_id} | Get a Workload Protection agent rule (US1-FED)
[**ListCSMThreatsAgentPolicies**](CSMThreatsAPI.md#ListCSMThreatsAgentPolicies) | **Get** /api/v2/remote_config/products/cws/policy | Get all Workload Protection policies
[**ListCSMThreatsAgentRules**](CSMThreatsAPI.md#ListCSMThreatsAgentRules) | **Get** /api/v2/remote_config/products/cws/agent_rules | Get all Workload Protection agent rules
[**ListCloudWorkloadSecurityAgentRules**](CSMThreatsAPI.md#ListCloudWorkloadSecurityAgentRules) | **Get** /api/v2/security_monitoring/cloud_workload_security/agent_rules | Get all Workload Protection agent rules (US1-FED)
[**UpdateCSMThreatsAgentPolicy**](CSMThreatsAPI.md#UpdateCSMThreatsAgentPolicy) | **Patch** /api/v2/remote_config/products/cws/policy/{policy_id} | Update a Workload Protection policy
[**UpdateCSMThreatsAgentRule**](CSMThreatsAPI.md#UpdateCSMThreatsAgentRule) | **Patch** /api/v2/remote_config/products/cws/agent_rules/{agent_rule_id} | Update a Workload Protection agent rule
[**UpdateCloudWorkloadSecurityAgentRule**](CSMThreatsAPI.md#UpdateCloudWorkloadSecurityAgentRule) | **Patch** /api/v2/security_monitoring/cloud_workload_security/agent_rules/{agent_rule_id} | Update a Workload Protection agent rule (US1-FED)



## CreateCSMThreatsAgentPolicy

> CloudWorkloadSecurityAgentPolicyResponse CreateCSMThreatsAgentPolicy(ctx).Body(body).Execute()

Create a Workload Protection policy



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
	body := *openapiclient.NewCloudWorkloadSecurityAgentPolicyCreateRequest(*openapiclient.NewCloudWorkloadSecurityAgentPolicyCreateData(*openapiclient.NewCloudWorkloadSecurityAgentPolicyCreateAttributes("my_agent_policy"), openapiclient.CloudWorkloadSecurityAgentPolicyType("policy"))) // CloudWorkloadSecurityAgentPolicyCreateRequest | The definition of the new Agent policy

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.CreateCSMThreatsAgentPolicy(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.CreateCSMThreatsAgentPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCSMThreatsAgentPolicy`: CloudWorkloadSecurityAgentPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.CreateCSMThreatsAgentPolicy`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCSMThreatsAgentPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CloudWorkloadSecurityAgentPolicyCreateRequest**](CloudWorkloadSecurityAgentPolicyCreateRequest.md) | The definition of the new Agent policy | 

### Return type

[**CloudWorkloadSecurityAgentPolicyResponse**](CloudWorkloadSecurityAgentPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCSMThreatsAgentRule

> CloudWorkloadSecurityAgentRuleResponse CreateCSMThreatsAgentRule(ctx).Body(body).Execute()

Create a Workload Protection agent rule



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
	body := *openapiclient.NewCloudWorkloadSecurityAgentRuleCreateRequest(*openapiclient.NewCloudWorkloadSecurityAgentRuleCreateData(*openapiclient.NewCloudWorkloadSecurityAgentRuleCreateAttributes("exec.file.name == "sh"", "my_agent_rule"), openapiclient.CloudWorkloadSecurityAgentRuleType("agent_rule"))) // CloudWorkloadSecurityAgentRuleCreateRequest | The definition of the new agent rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.CreateCSMThreatsAgentRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.CreateCSMThreatsAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCSMThreatsAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.CreateCSMThreatsAgentRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCSMThreatsAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CloudWorkloadSecurityAgentRuleCreateRequest**](CloudWorkloadSecurityAgentRuleCreateRequest.md) | The definition of the new agent rule | 

### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCloudWorkloadSecurityAgentRule

> CloudWorkloadSecurityAgentRuleResponse CreateCloudWorkloadSecurityAgentRule(ctx).Body(body).Execute()

Create a Workload Protection agent rule (US1-FED)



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
	body := *openapiclient.NewCloudWorkloadSecurityAgentRuleCreateRequest(*openapiclient.NewCloudWorkloadSecurityAgentRuleCreateData(*openapiclient.NewCloudWorkloadSecurityAgentRuleCreateAttributes("exec.file.name == "sh"", "my_agent_rule"), openapiclient.CloudWorkloadSecurityAgentRuleType("agent_rule"))) // CloudWorkloadSecurityAgentRuleCreateRequest | The definition of the new agent rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.CreateCloudWorkloadSecurityAgentRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.CreateCloudWorkloadSecurityAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCloudWorkloadSecurityAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.CreateCloudWorkloadSecurityAgentRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCloudWorkloadSecurityAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CloudWorkloadSecurityAgentRuleCreateRequest**](CloudWorkloadSecurityAgentRuleCreateRequest.md) | The definition of the new agent rule | 

### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCSMThreatsAgentPolicy

> DeleteCSMThreatsAgentPolicy(ctx, policyId).Execute()

Delete a Workload Protection policy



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
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CSMThreatsAPI.DeleteCSMThreatsAgentPolicy(context.Background(), policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.DeleteCSMThreatsAgentPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the Agent policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCSMThreatsAgentPolicyRequest struct via the builder pattern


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


## DeleteCSMThreatsAgentRule

> DeleteCSMThreatsAgentRule(ctx, agentRuleId).PolicyId(policyId).Execute()

Delete a Workload Protection agent rule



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CSMThreatsAPI.DeleteCSMThreatsAgentRule(context.Background(), agentRuleId).PolicyId(policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.DeleteCSMThreatsAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCSMThreatsAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **policyId** | **string** | The ID of the Agent policy | 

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


## DeleteCloudWorkloadSecurityAgentRule

> DeleteCloudWorkloadSecurityAgentRule(ctx, agentRuleId).Execute()

Delete a Workload Protection agent rule (US1-FED)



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CSMThreatsAPI.DeleteCloudWorkloadSecurityAgentRule(context.Background(), agentRuleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.DeleteCloudWorkloadSecurityAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCloudWorkloadSecurityAgentRuleRequest struct via the builder pattern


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


## DownloadCSMThreatsPolicy

> *os.File DownloadCSMThreatsPolicy(ctx).Execute()

Download the Workload Protection policy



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
	resp, r, err := apiClient.CSMThreatsAPI.DownloadCSMThreatsPolicy(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.DownloadCSMThreatsPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadCSMThreatsPolicy`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.DownloadCSMThreatsPolicy`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadCSMThreatsPolicyRequest struct via the builder pattern


### Return type

[***os.File**](*os.File.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/zip, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadCloudWorkloadPolicyFile

> *os.File DownloadCloudWorkloadPolicyFile(ctx).Execute()

Download the Workload Protection policy (US1-FED)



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
	resp, r, err := apiClient.CSMThreatsAPI.DownloadCloudWorkloadPolicyFile(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.DownloadCloudWorkloadPolicyFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadCloudWorkloadPolicyFile`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.DownloadCloudWorkloadPolicyFile`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadCloudWorkloadPolicyFileRequest struct via the builder pattern


### Return type

[***os.File**](*os.File.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/yaml, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCSMThreatsAgentPolicy

> CloudWorkloadSecurityAgentPolicyResponse GetCSMThreatsAgentPolicy(ctx, policyId).Execute()

Get a Workload Protection policy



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
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.GetCSMThreatsAgentPolicy(context.Background(), policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.GetCSMThreatsAgentPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCSMThreatsAgentPolicy`: CloudWorkloadSecurityAgentPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.GetCSMThreatsAgentPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the Agent policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCSMThreatsAgentPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CloudWorkloadSecurityAgentPolicyResponse**](CloudWorkloadSecurityAgentPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCSMThreatsAgentRule

> CloudWorkloadSecurityAgentRuleResponse GetCSMThreatsAgentRule(ctx, agentRuleId).PolicyId(policyId).Execute()

Get a Workload Protection agent rule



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.GetCSMThreatsAgentRule(context.Background(), agentRuleId).PolicyId(policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.GetCSMThreatsAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCSMThreatsAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.GetCSMThreatsAgentRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCSMThreatsAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **policyId** | **string** | The ID of the Agent policy | 

### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCloudWorkloadSecurityAgentRule

> CloudWorkloadSecurityAgentRuleResponse GetCloudWorkloadSecurityAgentRule(ctx, agentRuleId).Execute()

Get a Workload Protection agent rule (US1-FED)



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.GetCloudWorkloadSecurityAgentRule(context.Background(), agentRuleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.GetCloudWorkloadSecurityAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCloudWorkloadSecurityAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.GetCloudWorkloadSecurityAgentRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCloudWorkloadSecurityAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCSMThreatsAgentPolicies

> CloudWorkloadSecurityAgentPoliciesListResponse ListCSMThreatsAgentPolicies(ctx).Execute()

Get all Workload Protection policies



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
	resp, r, err := apiClient.CSMThreatsAPI.ListCSMThreatsAgentPolicies(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.ListCSMThreatsAgentPolicies``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCSMThreatsAgentPolicies`: CloudWorkloadSecurityAgentPoliciesListResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.ListCSMThreatsAgentPolicies`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCSMThreatsAgentPoliciesRequest struct via the builder pattern


### Return type

[**CloudWorkloadSecurityAgentPoliciesListResponse**](CloudWorkloadSecurityAgentPoliciesListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCSMThreatsAgentRules

> CloudWorkloadSecurityAgentRulesListResponse ListCSMThreatsAgentRules(ctx).PolicyId(policyId).Execute()

Get all Workload Protection agent rules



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
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.ListCSMThreatsAgentRules(context.Background()).PolicyId(policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.ListCSMThreatsAgentRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCSMThreatsAgentRules`: CloudWorkloadSecurityAgentRulesListResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.ListCSMThreatsAgentRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCSMThreatsAgentRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **policyId** | **string** | The ID of the Agent policy | 

### Return type

[**CloudWorkloadSecurityAgentRulesListResponse**](CloudWorkloadSecurityAgentRulesListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCloudWorkloadSecurityAgentRules

> CloudWorkloadSecurityAgentRulesListResponse ListCloudWorkloadSecurityAgentRules(ctx).Execute()

Get all Workload Protection agent rules (US1-FED)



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
	resp, r, err := apiClient.CSMThreatsAPI.ListCloudWorkloadSecurityAgentRules(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.ListCloudWorkloadSecurityAgentRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCloudWorkloadSecurityAgentRules`: CloudWorkloadSecurityAgentRulesListResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.ListCloudWorkloadSecurityAgentRules`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListCloudWorkloadSecurityAgentRulesRequest struct via the builder pattern


### Return type

[**CloudWorkloadSecurityAgentRulesListResponse**](CloudWorkloadSecurityAgentRulesListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCSMThreatsAgentPolicy

> CloudWorkloadSecurityAgentPolicyResponse UpdateCSMThreatsAgentPolicy(ctx, policyId).Body(body).Execute()

Update a Workload Protection policy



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
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy
	body := *openapiclient.NewCloudWorkloadSecurityAgentPolicyUpdateRequest(*openapiclient.NewCloudWorkloadSecurityAgentPolicyUpdateData(*openapiclient.NewCloudWorkloadSecurityAgentPolicyUpdateAttributes(), openapiclient.CloudWorkloadSecurityAgentPolicyType("policy"))) // CloudWorkloadSecurityAgentPolicyUpdateRequest | New definition of the Agent policy

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.UpdateCSMThreatsAgentPolicy(context.Background(), policyId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.UpdateCSMThreatsAgentPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCSMThreatsAgentPolicy`: CloudWorkloadSecurityAgentPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.UpdateCSMThreatsAgentPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the Agent policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCSMThreatsAgentPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CloudWorkloadSecurityAgentPolicyUpdateRequest**](CloudWorkloadSecurityAgentPolicyUpdateRequest.md) | New definition of the Agent policy | 

### Return type

[**CloudWorkloadSecurityAgentPolicyResponse**](CloudWorkloadSecurityAgentPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCSMThreatsAgentRule

> CloudWorkloadSecurityAgentRuleResponse UpdateCSMThreatsAgentRule(ctx, agentRuleId).Body(body).PolicyId(policyId).Execute()

Update a Workload Protection agent rule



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule
	body := *openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateRequest(*openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateData(*openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateAttributes(), openapiclient.CloudWorkloadSecurityAgentRuleType("agent_rule"))) // CloudWorkloadSecurityAgentRuleUpdateRequest | New definition of the agent rule
	policyId := "6517fcc1-cec7-4394-a655-8d6e9d085255" // string | The ID of the Agent policy (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.UpdateCSMThreatsAgentRule(context.Background(), agentRuleId).Body(body).PolicyId(policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.UpdateCSMThreatsAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCSMThreatsAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.UpdateCSMThreatsAgentRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCSMThreatsAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CloudWorkloadSecurityAgentRuleUpdateRequest**](CloudWorkloadSecurityAgentRuleUpdateRequest.md) | New definition of the agent rule | 
 **policyId** | **string** | The ID of the Agent policy | 

### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCloudWorkloadSecurityAgentRule

> CloudWorkloadSecurityAgentRuleResponse UpdateCloudWorkloadSecurityAgentRule(ctx, agentRuleId).Body(body).Execute()

Update a Workload Protection agent rule (US1-FED)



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
	agentRuleId := "3b5-v82-ns6" // string | The ID of the Agent rule
	body := *openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateRequest(*openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateData(*openapiclient.NewCloudWorkloadSecurityAgentRuleUpdateAttributes(), openapiclient.CloudWorkloadSecurityAgentRuleType("agent_rule"))) // CloudWorkloadSecurityAgentRuleUpdateRequest | New definition of the agent rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CSMThreatsAPI.UpdateCloudWorkloadSecurityAgentRule(context.Background(), agentRuleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMThreatsAPI.UpdateCloudWorkloadSecurityAgentRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCloudWorkloadSecurityAgentRule`: CloudWorkloadSecurityAgentRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMThreatsAPI.UpdateCloudWorkloadSecurityAgentRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentRuleId** | **string** | The ID of the Agent rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCloudWorkloadSecurityAgentRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CloudWorkloadSecurityAgentRuleUpdateRequest**](CloudWorkloadSecurityAgentRuleUpdateRequest.md) | New definition of the agent rule | 

### Return type

[**CloudWorkloadSecurityAgentRuleResponse**](CloudWorkloadSecurityAgentRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

