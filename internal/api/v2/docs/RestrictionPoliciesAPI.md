# \RestrictionPoliciesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteRestrictionPolicy**](RestrictionPoliciesAPI.md#DeleteRestrictionPolicy) | **Delete** /api/v2/restriction_policy/{resource_id} | Delete a restriction policy
[**GetRestrictionPolicy**](RestrictionPoliciesAPI.md#GetRestrictionPolicy) | **Get** /api/v2/restriction_policy/{resource_id} | Get a restriction policy
[**UpdateRestrictionPolicy**](RestrictionPoliciesAPI.md#UpdateRestrictionPolicy) | **Post** /api/v2/restriction_policy/{resource_id} | Update a restriction policy



## DeleteRestrictionPolicy

> DeleteRestrictionPolicy(ctx, resourceId).Execute()

Delete a restriction policy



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
	resourceId := "dashboard:abc-def-ghi" // string | Identifier, formatted as `type:id`. Supported types: `dashboard`, `integration-service`, `integration-webhook`, `notebook`, `reference-table`, `security-rule`, `slo`, `workflow`, `app-builder-app`, `connection`, `connection-group`, `rum-application`, `cross-org-connection`, `spreadsheet`, `on-call-schedule`, `on-call-escalation-policy`, `on-call-team-routing-rules.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.RestrictionPoliciesAPI.DeleteRestrictionPolicy(context.Background(), resourceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RestrictionPoliciesAPI.DeleteRestrictionPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**resourceId** | **string** | Identifier, formatted as &#x60;type:id&#x60;. Supported types: &#x60;dashboard&#x60;, &#x60;integration-service&#x60;, &#x60;integration-webhook&#x60;, &#x60;notebook&#x60;, &#x60;reference-table&#x60;, &#x60;security-rule&#x60;, &#x60;slo&#x60;, &#x60;workflow&#x60;, &#x60;app-builder-app&#x60;, &#x60;connection&#x60;, &#x60;connection-group&#x60;, &#x60;rum-application&#x60;, &#x60;cross-org-connection&#x60;, &#x60;spreadsheet&#x60;, &#x60;on-call-schedule&#x60;, &#x60;on-call-escalation-policy&#x60;, &#x60;on-call-team-routing-rules. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteRestrictionPolicyRequest struct via the builder pattern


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


## GetRestrictionPolicy

> RestrictionPolicyResponse GetRestrictionPolicy(ctx, resourceId).Execute()

Get a restriction policy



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
	resourceId := "dashboard:abc-def-ghi" // string | Identifier, formatted as `type:id`. Supported types: `dashboard`, `integration-service`, `integration-webhook`, `notebook`, `reference-table`, `security-rule`, `slo`, `workflow`, `app-builder-app`, `connection`, `connection-group`, `rum-application`, `cross-org-connection`, `spreadsheet`, `on-call-schedule`, `on-call-escalation-policy`, `on-call-team-routing-rules.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RestrictionPoliciesAPI.GetRestrictionPolicy(context.Background(), resourceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RestrictionPoliciesAPI.GetRestrictionPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRestrictionPolicy`: RestrictionPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `RestrictionPoliciesAPI.GetRestrictionPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**resourceId** | **string** | Identifier, formatted as &#x60;type:id&#x60;. Supported types: &#x60;dashboard&#x60;, &#x60;integration-service&#x60;, &#x60;integration-webhook&#x60;, &#x60;notebook&#x60;, &#x60;reference-table&#x60;, &#x60;security-rule&#x60;, &#x60;slo&#x60;, &#x60;workflow&#x60;, &#x60;app-builder-app&#x60;, &#x60;connection&#x60;, &#x60;connection-group&#x60;, &#x60;rum-application&#x60;, &#x60;cross-org-connection&#x60;, &#x60;spreadsheet&#x60;, &#x60;on-call-schedule&#x60;, &#x60;on-call-escalation-policy&#x60;, &#x60;on-call-team-routing-rules. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRestrictionPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**RestrictionPolicyResponse**](RestrictionPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateRestrictionPolicy

> RestrictionPolicyResponse UpdateRestrictionPolicy(ctx, resourceId).Body(body).AllowSelfLockout(allowSelfLockout).Execute()

Update a restriction policy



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
	resourceId := "dashboard:abc-def-ghi" // string | Identifier, formatted as `type:id`. Supported types: `dashboard`, `integration-service`, `integration-webhook`, `notebook`, `reference-table`, `security-rule`, `slo`, `workflow`, `app-builder-app`, `connection`, `connection-group`, `rum-application`, `cross-org-connection`, `spreadsheet`, `on-call-schedule`, `on-call-escalation-policy`, `on-call-team-routing-rules.
	body := *openapiclient.NewRestrictionPolicyUpdateRequest(*openapiclient.NewRestrictionPolicy(*openapiclient.NewRestrictionPolicyAttributes([]openapiclient.RestrictionPolicyBinding{*openapiclient.NewRestrictionPolicyBinding([]string{"Principals_example"}, "editor")}), "dashboard:abc-def-ghi", openapiclient.RestrictionPolicyType("restriction_policy"))) // RestrictionPolicyUpdateRequest | Restriction policy payload
	allowSelfLockout := true // bool | Allows admins (users with the `user_access_manage` permission) to remove their own access from the resource if set to `true`. By default, this is set to `false`, preventing admins from locking themselves out. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RestrictionPoliciesAPI.UpdateRestrictionPolicy(context.Background(), resourceId).Body(body).AllowSelfLockout(allowSelfLockout).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RestrictionPoliciesAPI.UpdateRestrictionPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateRestrictionPolicy`: RestrictionPolicyResponse
	fmt.Fprintf(os.Stdout, "Response from `RestrictionPoliciesAPI.UpdateRestrictionPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**resourceId** | **string** | Identifier, formatted as &#x60;type:id&#x60;. Supported types: &#x60;dashboard&#x60;, &#x60;integration-service&#x60;, &#x60;integration-webhook&#x60;, &#x60;notebook&#x60;, &#x60;reference-table&#x60;, &#x60;security-rule&#x60;, &#x60;slo&#x60;, &#x60;workflow&#x60;, &#x60;app-builder-app&#x60;, &#x60;connection&#x60;, &#x60;connection-group&#x60;, &#x60;rum-application&#x60;, &#x60;cross-org-connection&#x60;, &#x60;spreadsheet&#x60;, &#x60;on-call-schedule&#x60;, &#x60;on-call-escalation-policy&#x60;, &#x60;on-call-team-routing-rules. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateRestrictionPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RestrictionPolicyUpdateRequest**](RestrictionPolicyUpdateRequest.md) | Restriction policy payload | 
 **allowSelfLockout** | **bool** | Allows admins (users with the &#x60;user_access_manage&#x60; permission) to remove their own access from the resource if set to &#x60;true&#x60;. By default, this is set to &#x60;false&#x60;, preventing admins from locking themselves out. | 

### Return type

[**RestrictionPolicyResponse**](RestrictionPolicyResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

