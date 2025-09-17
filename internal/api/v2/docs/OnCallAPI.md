# \OnCallAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateOnCallEscalationPolicy**](OnCallAPI.md#CreateOnCallEscalationPolicy) | **Post** /api/v2/on-call/escalation-policies | Create On-Call escalation policy
[**CreateOnCallSchedule**](OnCallAPI.md#CreateOnCallSchedule) | **Post** /api/v2/on-call/schedules | Create On-Call schedule
[**DeleteOnCallEscalationPolicy**](OnCallAPI.md#DeleteOnCallEscalationPolicy) | **Delete** /api/v2/on-call/escalation-policies/{policy_id} | Delete On-Call escalation policy
[**DeleteOnCallSchedule**](OnCallAPI.md#DeleteOnCallSchedule) | **Delete** /api/v2/on-call/schedules/{schedule_id} | Delete On-Call schedule
[**GetOnCallEscalationPolicy**](OnCallAPI.md#GetOnCallEscalationPolicy) | **Get** /api/v2/on-call/escalation-policies/{policy_id} | Get On-Call escalation policy
[**GetOnCallSchedule**](OnCallAPI.md#GetOnCallSchedule) | **Get** /api/v2/on-call/schedules/{schedule_id} | Get On-Call schedule
[**GetOnCallTeamRoutingRules**](OnCallAPI.md#GetOnCallTeamRoutingRules) | **Get** /api/v2/on-call/teams/{team_id}/routing-rules | Get On-Call team routing rules
[**GetScheduleOnCallUser**](OnCallAPI.md#GetScheduleOnCallUser) | **Get** /api/v2/on-call/schedules/{schedule_id}/on-call | Get the schedule on-call user
[**GetTeamOnCallUsers**](OnCallAPI.md#GetTeamOnCallUsers) | **Get** /api/v2/on-call/teams/{team_id}/on-call | Get team on-call users
[**SetOnCallTeamRoutingRules**](OnCallAPI.md#SetOnCallTeamRoutingRules) | **Put** /api/v2/on-call/teams/{team_id}/routing-rules | Set On-Call team routing rules
[**UpdateOnCallEscalationPolicy**](OnCallAPI.md#UpdateOnCallEscalationPolicy) | **Put** /api/v2/on-call/escalation-policies/{policy_id} | Update On-Call escalation policy
[**UpdateOnCallSchedule**](OnCallAPI.md#UpdateOnCallSchedule) | **Put** /api/v2/on-call/schedules/{schedule_id} | Update On-Call schedule



## CreateOnCallEscalationPolicy

> EscalationPolicy CreateOnCallEscalationPolicy(ctx).EscalationPolicyCreateRequest(escalationPolicyCreateRequest).Include(include).Execute()

Create On-Call escalation policy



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
	escalationPolicyCreateRequest := *openapiclient.NewEscalationPolicyCreateRequest(*openapiclient.NewEscalationPolicyCreateRequestData(*openapiclient.NewEscalationPolicyCreateRequestDataAttributes("On-Call Escalation Policy", []openapiclient.EscalationPolicyCreateRequestDataAttributesStepsItems{*openapiclient.NewEscalationPolicyCreateRequestDataAttributesStepsItems([]openapiclient.EscalationPolicyStepTarget{*openapiclient.NewEscalationPolicyStepTarget()})}), openapiclient.EscalationPolicyCreateRequestDataType("policies"))) // EscalationPolicyCreateRequest | 
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `steps`, `steps.targets`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.CreateOnCallEscalationPolicy(context.Background()).EscalationPolicyCreateRequest(escalationPolicyCreateRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.CreateOnCallEscalationPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOnCallEscalationPolicy`: EscalationPolicy
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.CreateOnCallEscalationPolicy`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOnCallEscalationPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **escalationPolicyCreateRequest** | [**EscalationPolicyCreateRequest**](EscalationPolicyCreateRequest.md) |  | 
 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;steps&#x60;, &#x60;steps.targets&#x60;. | 

### Return type

[**EscalationPolicy**](EscalationPolicy.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateOnCallSchedule

> Schedule CreateOnCallSchedule(ctx).ScheduleCreateRequest(scheduleCreateRequest).Include(include).Execute()

Create On-Call schedule



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	scheduleCreateRequest := *openapiclient.NewScheduleCreateRequest(*openapiclient.NewScheduleCreateRequestData(*openapiclient.NewScheduleCreateRequestDataAttributes([]openapiclient.ScheduleCreateRequestDataAttributesLayersItems{*openapiclient.NewScheduleCreateRequestDataAttributesLayersItems(time.Now(), *openapiclient.NewLayerAttributesInterval(), []openapiclient.ScheduleRequestDataAttributesLayersItemsMembersItems{*openapiclient.NewScheduleRequestDataAttributesLayersItemsMembersItems()}, "Primary On-Call Layer", time.Now())}, "Team A On-Call", "America/New_York"), openapiclient.ScheduleCreateRequestDataType("schedules"))) // ScheduleCreateRequest | 
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `layers`, `layers.members`, `layers.members.user`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.CreateOnCallSchedule(context.Background()).ScheduleCreateRequest(scheduleCreateRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.CreateOnCallSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOnCallSchedule`: Schedule
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.CreateOnCallSchedule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOnCallScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scheduleCreateRequest** | [**ScheduleCreateRequest**](ScheduleCreateRequest.md) |  | 
 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;layers&#x60;, &#x60;layers.members&#x60;, &#x60;layers.members.user&#x60;. | 

### Return type

[**Schedule**](Schedule.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteOnCallEscalationPolicy

> DeleteOnCallEscalationPolicy(ctx, policyId).Execute()

Delete On-Call escalation policy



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
	policyId := "a3000000-0000-0000-0000-000000000000" // string | The ID of the escalation policy

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OnCallAPI.DeleteOnCallEscalationPolicy(context.Background(), policyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.DeleteOnCallEscalationPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the escalation policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOnCallEscalationPolicyRequest struct via the builder pattern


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


## DeleteOnCallSchedule

> DeleteOnCallSchedule(ctx, scheduleId).Execute()

Delete On-Call schedule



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
	scheduleId := "3653d3c6-0c75-11ea-ad28-fb5701eabc7d" // string | The ID of the schedule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OnCallAPI.DeleteOnCallSchedule(context.Background(), scheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.DeleteOnCallSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The ID of the schedule | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOnCallScheduleRequest struct via the builder pattern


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


## GetOnCallEscalationPolicy

> EscalationPolicy GetOnCallEscalationPolicy(ctx, policyId).Include(include).Execute()

Get On-Call escalation policy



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
	policyId := "a3000000-0000-0000-0000-000000000000" // string | The ID of the escalation policy
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `steps`, `steps.targets`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.GetOnCallEscalationPolicy(context.Background(), policyId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.GetOnCallEscalationPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnCallEscalationPolicy`: EscalationPolicy
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.GetOnCallEscalationPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the escalation policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnCallEscalationPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;steps&#x60;, &#x60;steps.targets&#x60;. | 

### Return type

[**EscalationPolicy**](EscalationPolicy.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOnCallSchedule

> Schedule GetOnCallSchedule(ctx, scheduleId).Include(include).Execute()

Get On-Call schedule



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
	scheduleId := "3653d3c6-0c75-11ea-ad28-fb5701eabc7d" // string | The ID of the schedule
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `layers`, `layers.members`, `layers.members.user`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.GetOnCallSchedule(context.Background(), scheduleId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.GetOnCallSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnCallSchedule`: Schedule
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.GetOnCallSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The ID of the schedule | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnCallScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;layers&#x60;, &#x60;layers.members&#x60;, &#x60;layers.members.user&#x60;. | 

### Return type

[**Schedule**](Schedule.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetOnCallTeamRoutingRules

> TeamRoutingRules GetOnCallTeamRoutingRules(ctx, teamId).Include(include).Execute()

Get On-Call team routing rules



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
	teamId := "27590dae-47be-4a7d-9abf-8f4e45124020" // string | The team ID
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `rules`, `rules.policy`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.GetOnCallTeamRoutingRules(context.Background(), teamId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.GetOnCallTeamRoutingRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOnCallTeamRoutingRules`: TeamRoutingRules
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.GetOnCallTeamRoutingRules`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | The team ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOnCallTeamRoutingRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;rules&#x60;, &#x60;rules.policy&#x60;. | 

### Return type

[**TeamRoutingRules**](TeamRoutingRules.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduleOnCallUser

> Shift GetScheduleOnCallUser(ctx, scheduleId).Include(include).FilterAtTs(filterAtTs).Execute()

Get the schedule on-call user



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
	scheduleId := "3653d3c6-0c75-11ea-ad28-fb5701eabc7d" // string | The ID of the schedule.
	include := "include_example" // string | Specifies related resources to include in the response as a comma-separated list. Allowed value: `user`. (optional)
	filterAtTs := "2025-05-07T02:53:01Z" // string | Retrieves the on-call user at the given timestamp (ISO-8601). Defaults to the current time if omitted.\" (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.GetScheduleOnCallUser(context.Background(), scheduleId).Include(include).FilterAtTs(filterAtTs).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.GetScheduleOnCallUser``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduleOnCallUser`: Shift
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.GetScheduleOnCallUser`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The ID of the schedule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduleOnCallUserRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Specifies related resources to include in the response as a comma-separated list. Allowed value: &#x60;user&#x60;. | 
 **filterAtTs** | **string** | Retrieves the on-call user at the given timestamp (ISO-8601). Defaults to the current time if omitted.\&quot; | 

### Return type

[**Shift**](Shift.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTeamOnCallUsers

> TeamOnCallResponders GetTeamOnCallUsers(ctx, teamId).Include(include).Execute()

Get team on-call users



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
	teamId := "27590dae-47be-4a7d-9abf-8f4e45124020" // string | The team ID
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `responders`, `escalations`, `escalations.responders`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.GetTeamOnCallUsers(context.Background(), teamId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.GetTeamOnCallUsers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeamOnCallUsers`: TeamOnCallResponders
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.GetTeamOnCallUsers`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | The team ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamOnCallUsersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;responders&#x60;, &#x60;escalations&#x60;, &#x60;escalations.responders&#x60;. | 

### Return type

[**TeamOnCallResponders**](TeamOnCallResponders.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetOnCallTeamRoutingRules

> TeamRoutingRules SetOnCallTeamRoutingRules(ctx, teamId).TeamRoutingRulesRequest(teamRoutingRulesRequest).Include(include).Execute()

Set On-Call team routing rules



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
	teamId := "27590dae-47be-4a7d-9abf-8f4e45124020" // string | The team ID
	teamRoutingRulesRequest := *openapiclient.NewTeamRoutingRulesRequest() // TeamRoutingRulesRequest | 
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `rules`, `rules.policy`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.SetOnCallTeamRoutingRules(context.Background(), teamId).TeamRoutingRulesRequest(teamRoutingRulesRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.SetOnCallTeamRoutingRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetOnCallTeamRoutingRules`: TeamRoutingRules
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.SetOnCallTeamRoutingRules`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | The team ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetOnCallTeamRoutingRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **teamRoutingRulesRequest** | [**TeamRoutingRulesRequest**](TeamRoutingRulesRequest.md) |  | 
 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;rules&#x60;, &#x60;rules.policy&#x60;. | 

### Return type

[**TeamRoutingRules**](TeamRoutingRules.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOnCallEscalationPolicy

> EscalationPolicy UpdateOnCallEscalationPolicy(ctx, policyId).EscalationPolicyUpdateRequest(escalationPolicyUpdateRequest).Include(include).Execute()

Update On-Call escalation policy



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
	policyId := "a3000000-0000-0000-0000-000000000000" // string | The ID of the escalation policy
	escalationPolicyUpdateRequest := *openapiclient.NewEscalationPolicyUpdateRequest(*openapiclient.NewEscalationPolicyUpdateRequestData(*openapiclient.NewEscalationPolicyUpdateRequestDataAttributes("On-Call Escalation Policy", []openapiclient.EscalationPolicyUpdateRequestDataAttributesStepsItems{*openapiclient.NewEscalationPolicyUpdateRequestDataAttributesStepsItems([]openapiclient.EscalationPolicyStepTarget{*openapiclient.NewEscalationPolicyStepTarget()})}), "00000000-aba1-0000-0000-000000000000", openapiclient.EscalationPolicyUpdateRequestDataType("policies"))) // EscalationPolicyUpdateRequest | 
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `steps`, `steps.targets`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.UpdateOnCallEscalationPolicy(context.Background(), policyId).EscalationPolicyUpdateRequest(escalationPolicyUpdateRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.UpdateOnCallEscalationPolicy``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOnCallEscalationPolicy`: EscalationPolicy
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.UpdateOnCallEscalationPolicy`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**policyId** | **string** | The ID of the escalation policy | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOnCallEscalationPolicyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **escalationPolicyUpdateRequest** | [**EscalationPolicyUpdateRequest**](EscalationPolicyUpdateRequest.md) |  | 
 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;steps&#x60;, &#x60;steps.targets&#x60;. | 

### Return type

[**EscalationPolicy**](EscalationPolicy.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOnCallSchedule

> Schedule UpdateOnCallSchedule(ctx, scheduleId).ScheduleUpdateRequest(scheduleUpdateRequest).Include(include).Execute()

Update On-Call schedule



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	scheduleId := "3653d3c6-0c75-11ea-ad28-fb5701eabc7d" // string | The ID of the schedule
	scheduleUpdateRequest := *openapiclient.NewScheduleUpdateRequest(*openapiclient.NewScheduleUpdateRequestData(*openapiclient.NewScheduleUpdateRequestDataAttributes([]openapiclient.ScheduleUpdateRequestDataAttributesLayersItems{*openapiclient.NewScheduleUpdateRequestDataAttributesLayersItems(time.Now(), *openapiclient.NewLayerAttributesInterval(), []openapiclient.ScheduleRequestDataAttributesLayersItemsMembersItems{*openapiclient.NewScheduleRequestDataAttributesLayersItemsMembersItems()}, "Primary On-Call Layer", time.Now())}, "Primary On-Call", "America/New_York"), "3653d3c6-0c75-11ea-ad28-fb5701eabc7d", openapiclient.ScheduleUpdateRequestDataType("schedules"))) // ScheduleUpdateRequest | 
	include := "include_example" // string | Comma-separated list of included relationships to be returned. Allowed values: `teams`, `layers`, `layers.members`, `layers.members.user`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OnCallAPI.UpdateOnCallSchedule(context.Background(), scheduleId).ScheduleUpdateRequest(scheduleUpdateRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallAPI.UpdateOnCallSchedule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOnCallSchedule`: Schedule
	fmt.Fprintf(os.Stdout, "Response from `OnCallAPI.UpdateOnCallSchedule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The ID of the schedule | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOnCallScheduleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **scheduleUpdateRequest** | [**ScheduleUpdateRequest**](ScheduleUpdateRequest.md) |  | 
 **include** | **string** | Comma-separated list of included relationships to be returned. Allowed values: &#x60;teams&#x60;, &#x60;layers&#x60;, &#x60;layers.members&#x60;, &#x60;layers.members.user&#x60;. | 

### Return type

[**Schedule**](Schedule.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

