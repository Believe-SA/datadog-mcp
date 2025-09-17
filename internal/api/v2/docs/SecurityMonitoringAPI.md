# \SecurityMonitoringAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelHistoricalJob**](SecurityMonitoringAPI.md#CancelHistoricalJob) | **Patch** /api/v2/siem-historical-detections/jobs/{job_id}/cancel | Cancel a historical job
[**ConvertExistingSecurityMonitoringRule**](SecurityMonitoringAPI.md#ConvertExistingSecurityMonitoringRule) | **Get** /api/v2/security_monitoring/rules/{rule_id}/convert | Convert an existing rule from JSON to Terraform
[**ConvertJobResultToSignal**](SecurityMonitoringAPI.md#ConvertJobResultToSignal) | **Post** /api/v2/siem-historical-detections/jobs/signal_convert | Convert a job result to a signal
[**ConvertSecurityMonitoringRuleFromJSONToTerraform**](SecurityMonitoringAPI.md#ConvertSecurityMonitoringRuleFromJSONToTerraform) | **Post** /api/v2/security_monitoring/rules/convert | Convert a rule from JSON to Terraform
[**CreateCustomFramework**](SecurityMonitoringAPI.md#CreateCustomFramework) | **Post** /api/v2/cloud_security_management/custom_frameworks | Create a custom framework
[**CreateSecurityFilter**](SecurityMonitoringAPI.md#CreateSecurityFilter) | **Post** /api/v2/security_monitoring/configuration/security_filters | Create a security filter
[**CreateSecurityMonitoringRule**](SecurityMonitoringAPI.md#CreateSecurityMonitoringRule) | **Post** /api/v2/security_monitoring/rules | Create a detection rule
[**CreateSecurityMonitoringSuppression**](SecurityMonitoringAPI.md#CreateSecurityMonitoringSuppression) | **Post** /api/v2/security_monitoring/configuration/suppressions | Create a suppression rule
[**CreateSignalNotificationRule**](SecurityMonitoringAPI.md#CreateSignalNotificationRule) | **Post** /api/v2/security/signals/notification_rules | Create a new signal-based notification rule
[**CreateVulnerabilityNotificationRule**](SecurityMonitoringAPI.md#CreateVulnerabilityNotificationRule) | **Post** /api/v2/security/vulnerabilities/notification_rules | Create a new vulnerability-based notification rule
[**DeleteCustomFramework**](SecurityMonitoringAPI.md#DeleteCustomFramework) | **Delete** /api/v2/cloud_security_management/custom_frameworks/{handle}/{version} | Delete a custom framework
[**DeleteHistoricalJob**](SecurityMonitoringAPI.md#DeleteHistoricalJob) | **Delete** /api/v2/siem-historical-detections/jobs/{job_id} | Delete an existing job
[**DeleteSecurityFilter**](SecurityMonitoringAPI.md#DeleteSecurityFilter) | **Delete** /api/v2/security_monitoring/configuration/security_filters/{security_filter_id} | Delete a security filter
[**DeleteSecurityMonitoringRule**](SecurityMonitoringAPI.md#DeleteSecurityMonitoringRule) | **Delete** /api/v2/security_monitoring/rules/{rule_id} | Delete an existing rule
[**DeleteSecurityMonitoringSuppression**](SecurityMonitoringAPI.md#DeleteSecurityMonitoringSuppression) | **Delete** /api/v2/security_monitoring/configuration/suppressions/{suppression_id} | Delete a suppression rule
[**DeleteSignalNotificationRule**](SecurityMonitoringAPI.md#DeleteSignalNotificationRule) | **Delete** /api/v2/security/signals/notification_rules/{id} | Delete a signal-based notification rule
[**DeleteVulnerabilityNotificationRule**](SecurityMonitoringAPI.md#DeleteVulnerabilityNotificationRule) | **Delete** /api/v2/security/vulnerabilities/notification_rules/{id} | Delete a vulnerability-based notification rule
[**EditSecurityMonitoringSignalAssignee**](SecurityMonitoringAPI.md#EditSecurityMonitoringSignalAssignee) | **Patch** /api/v2/security_monitoring/signals/{signal_id}/assignee | Modify the triage assignee of a security signal
[**EditSecurityMonitoringSignalIncidents**](SecurityMonitoringAPI.md#EditSecurityMonitoringSignalIncidents) | **Patch** /api/v2/security_monitoring/signals/{signal_id}/incidents | Change the related incidents of a security signal
[**EditSecurityMonitoringSignalState**](SecurityMonitoringAPI.md#EditSecurityMonitoringSignalState) | **Patch** /api/v2/security_monitoring/signals/{signal_id}/state | Change the triage state of a security signal
[**GetCustomFramework**](SecurityMonitoringAPI.md#GetCustomFramework) | **Get** /api/v2/cloud_security_management/custom_frameworks/{handle}/{version} | Get a custom framework
[**GetFinding**](SecurityMonitoringAPI.md#GetFinding) | **Get** /api/v2/posture_management/findings/{finding_id} | Get a finding
[**GetHistoricalJob**](SecurityMonitoringAPI.md#GetHistoricalJob) | **Get** /api/v2/siem-historical-detections/jobs/{job_id} | Get a job&#39;s details
[**GetResourceEvaluationFilters**](SecurityMonitoringAPI.md#GetResourceEvaluationFilters) | **Get** /api/v2/cloud_security_management/resource_filters | List resource filters
[**GetRuleVersionHistory**](SecurityMonitoringAPI.md#GetRuleVersionHistory) | **Get** /api/v2/security_monitoring/rules/{rule_id}/version_history | Get a rule&#39;s version history
[**GetSBOM**](SecurityMonitoringAPI.md#GetSBOM) | **Get** /api/v2/security/sboms/{asset_type} | Get SBOM
[**GetSecurityFilter**](SecurityMonitoringAPI.md#GetSecurityFilter) | **Get** /api/v2/security_monitoring/configuration/security_filters/{security_filter_id} | Get a security filter
[**GetSecurityMonitoringHistsignal**](SecurityMonitoringAPI.md#GetSecurityMonitoringHistsignal) | **Get** /api/v2/siem-historical-detections/histsignals/{histsignal_id} | Get a hist signal&#39;s details
[**GetSecurityMonitoringHistsignalsByJobId**](SecurityMonitoringAPI.md#GetSecurityMonitoringHistsignalsByJobId) | **Get** /api/v2/siem-historical-detections/jobs/{job_id}/histsignals | Get a job&#39;s hist signals
[**GetSecurityMonitoringRule**](SecurityMonitoringAPI.md#GetSecurityMonitoringRule) | **Get** /api/v2/security_monitoring/rules/{rule_id} | Get a rule&#39;s details
[**GetSecurityMonitoringSignal**](SecurityMonitoringAPI.md#GetSecurityMonitoringSignal) | **Get** /api/v2/security_monitoring/signals/{signal_id} | Get a signal&#39;s details
[**GetSecurityMonitoringSuppression**](SecurityMonitoringAPI.md#GetSecurityMonitoringSuppression) | **Get** /api/v2/security_monitoring/configuration/suppressions/{suppression_id} | Get a suppression rule
[**GetSignalNotificationRule**](SecurityMonitoringAPI.md#GetSignalNotificationRule) | **Get** /api/v2/security/signals/notification_rules/{id} | Get details of a signal-based notification rule
[**GetSignalNotificationRules**](SecurityMonitoringAPI.md#GetSignalNotificationRules) | **Get** /api/v2/security/signals/notification_rules | Get the list of signal-based notification rules
[**GetSuppressionsAffectingFutureRule**](SecurityMonitoringAPI.md#GetSuppressionsAffectingFutureRule) | **Post** /api/v2/security_monitoring/configuration/suppressions/rules | Get suppressions affecting future rule
[**GetSuppressionsAffectingRule**](SecurityMonitoringAPI.md#GetSuppressionsAffectingRule) | **Get** /api/v2/security_monitoring/configuration/suppressions/rules/{rule_id} | Get suppressions affecting a specific rule
[**GetVulnerabilityNotificationRule**](SecurityMonitoringAPI.md#GetVulnerabilityNotificationRule) | **Get** /api/v2/security/vulnerabilities/notification_rules/{id} | Get details of a vulnerability notification rule
[**GetVulnerabilityNotificationRules**](SecurityMonitoringAPI.md#GetVulnerabilityNotificationRules) | **Get** /api/v2/security/vulnerabilities/notification_rules | Get the list of vulnerability notification rules
[**ListAssetsSBOMs**](SecurityMonitoringAPI.md#ListAssetsSBOMs) | **Get** /api/v2/security/sboms | List assets SBOMs
[**ListFindings**](SecurityMonitoringAPI.md#ListFindings) | **Get** /api/v2/posture_management/findings | List findings
[**ListHistoricalJobs**](SecurityMonitoringAPI.md#ListHistoricalJobs) | **Get** /api/v2/siem-historical-detections/jobs | List historical jobs
[**ListSecurityFilters**](SecurityMonitoringAPI.md#ListSecurityFilters) | **Get** /api/v2/security_monitoring/configuration/security_filters | Get all security filters
[**ListSecurityMonitoringHistsignals**](SecurityMonitoringAPI.md#ListSecurityMonitoringHistsignals) | **Get** /api/v2/siem-historical-detections/histsignals | List hist signals
[**ListSecurityMonitoringRules**](SecurityMonitoringAPI.md#ListSecurityMonitoringRules) | **Get** /api/v2/security_monitoring/rules | List rules
[**ListSecurityMonitoringSignals**](SecurityMonitoringAPI.md#ListSecurityMonitoringSignals) | **Get** /api/v2/security_monitoring/signals | Get a quick list of security signals
[**ListSecurityMonitoringSuppressions**](SecurityMonitoringAPI.md#ListSecurityMonitoringSuppressions) | **Get** /api/v2/security_monitoring/configuration/suppressions | Get all suppression rules
[**ListVulnerabilities**](SecurityMonitoringAPI.md#ListVulnerabilities) | **Get** /api/v2/security/vulnerabilities | List vulnerabilities
[**ListVulnerableAssets**](SecurityMonitoringAPI.md#ListVulnerableAssets) | **Get** /api/v2/security/assets | List vulnerable assets
[**MuteFindings**](SecurityMonitoringAPI.md#MuteFindings) | **Patch** /api/v2/posture_management/findings | Mute or unmute a batch of findings
[**PatchSignalNotificationRule**](SecurityMonitoringAPI.md#PatchSignalNotificationRule) | **Patch** /api/v2/security/signals/notification_rules/{id} | Patch a signal-based notification rule
[**PatchVulnerabilityNotificationRule**](SecurityMonitoringAPI.md#PatchVulnerabilityNotificationRule) | **Patch** /api/v2/security/vulnerabilities/notification_rules/{id} | Patch a vulnerability-based notification rule
[**RunHistoricalJob**](SecurityMonitoringAPI.md#RunHistoricalJob) | **Post** /api/v2/siem-historical-detections/jobs | Run a historical job
[**SearchSecurityMonitoringHistsignals**](SecurityMonitoringAPI.md#SearchSecurityMonitoringHistsignals) | **Get** /api/v2/siem-historical-detections/histsignals/search | Search hist signals
[**SearchSecurityMonitoringSignals**](SecurityMonitoringAPI.md#SearchSecurityMonitoringSignals) | **Post** /api/v2/security_monitoring/signals/search | Get a list of security signals
[**TestExistingSecurityMonitoringRule**](SecurityMonitoringAPI.md#TestExistingSecurityMonitoringRule) | **Post** /api/v2/security_monitoring/rules/{rule_id}/test | Test an existing rule
[**TestSecurityMonitoringRule**](SecurityMonitoringAPI.md#TestSecurityMonitoringRule) | **Post** /api/v2/security_monitoring/rules/test | Test a rule
[**UpdateCustomFramework**](SecurityMonitoringAPI.md#UpdateCustomFramework) | **Put** /api/v2/cloud_security_management/custom_frameworks/{handle}/{version} | Update a custom framework
[**UpdateResourceEvaluationFilters**](SecurityMonitoringAPI.md#UpdateResourceEvaluationFilters) | **Put** /api/v2/cloud_security_management/resource_filters | Update resource filters
[**UpdateSecurityFilter**](SecurityMonitoringAPI.md#UpdateSecurityFilter) | **Patch** /api/v2/security_monitoring/configuration/security_filters/{security_filter_id} | Update a security filter
[**UpdateSecurityMonitoringRule**](SecurityMonitoringAPI.md#UpdateSecurityMonitoringRule) | **Put** /api/v2/security_monitoring/rules/{rule_id} | Update an existing rule
[**UpdateSecurityMonitoringSuppression**](SecurityMonitoringAPI.md#UpdateSecurityMonitoringSuppression) | **Patch** /api/v2/security_monitoring/configuration/suppressions/{suppression_id} | Update a suppression rule
[**ValidateSecurityMonitoringRule**](SecurityMonitoringAPI.md#ValidateSecurityMonitoringRule) | **Post** /api/v2/security_monitoring/rules/validation | Validate a detection rule
[**ValidateSecurityMonitoringSuppression**](SecurityMonitoringAPI.md#ValidateSecurityMonitoringSuppression) | **Post** /api/v2/security_monitoring/configuration/suppressions/validation | Validate a suppression rule



## CancelHistoricalJob

> CancelHistoricalJob(ctx, jobId).Execute()

Cancel a historical job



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
	jobId := "jobId_example" // string | The ID of the job.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.CancelHistoricalJob(context.Background(), jobId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CancelHistoricalJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The ID of the job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelHistoricalJobRequest struct via the builder pattern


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


## ConvertExistingSecurityMonitoringRule

> SecurityMonitoringRuleConvertResponse ConvertExistingSecurityMonitoringRule(ctx, ruleId).Execute()

Convert an existing rule from JSON to Terraform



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
	resp, r, err := apiClient.SecurityMonitoringAPI.ConvertExistingSecurityMonitoringRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ConvertExistingSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ConvertExistingSecurityMonitoringRule`: SecurityMonitoringRuleConvertResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ConvertExistingSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiConvertExistingSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringRuleConvertResponse**](SecurityMonitoringRuleConvertResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ConvertJobResultToSignal

> ConvertJobResultToSignal(ctx).Body(body).Execute()

Convert a job result to a signal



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
	body := *openapiclient.NewConvertJobResultsToSignalsRequest() // ConvertJobResultsToSignalsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.ConvertJobResultToSignal(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ConvertJobResultToSignal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiConvertJobResultToSignalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ConvertJobResultsToSignalsRequest**](ConvertJobResultsToSignalsRequest.md) |  | 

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


## ConvertSecurityMonitoringRuleFromJSONToTerraform

> SecurityMonitoringRuleConvertResponse ConvertSecurityMonitoringRuleFromJSONToTerraform(ctx).Body(body).Execute()

Convert a rule from JSON to Terraform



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
	body := openapiclient.SecurityMonitoringRuleConvertPayload{SecurityMonitoringSignalRulePayload: openapiclient.NewSecurityMonitoringSignalRulePayload([]openapiclient.SecurityMonitoringRuleCaseCreate{*openapiclient.NewSecurityMonitoringRuleCaseCreate(openapiclient.SecurityMonitoringRuleSeverity("info"))}, true, "Message_example", "My security monitoring rule.", *openapiclient.NewSecurityMonitoringRuleOptions(), []openapiclient.SecurityMonitoringSignalRuleQuery{*openapiclient.NewSecurityMonitoringSignalRuleQuery("org-ru1-e1d")})} // SecurityMonitoringRuleConvertPayload | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ConvertSecurityMonitoringRuleFromJSONToTerraform(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ConvertSecurityMonitoringRuleFromJSONToTerraform``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ConvertSecurityMonitoringRuleFromJSONToTerraform`: SecurityMonitoringRuleConvertResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ConvertSecurityMonitoringRuleFromJSONToTerraform`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiConvertSecurityMonitoringRuleFromJSONToTerraformRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringRuleConvertPayload**](SecurityMonitoringRuleConvertPayload.md) |  | 

### Return type

[**SecurityMonitoringRuleConvertResponse**](SecurityMonitoringRuleConvertResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCustomFramework

> CreateCustomFrameworkResponse CreateCustomFramework(ctx).Body(body).Execute()

Create a custom framework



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
	body := *openapiclient.NewCreateCustomFrameworkRequest(*openapiclient.NewCustomFrameworkData(*openapiclient.NewCustomFrameworkDataAttributes("sec2", "security-framework", []openapiclient.CustomFrameworkRequirement{*openapiclient.NewCustomFrameworkRequirement([]openapiclient.CustomFrameworkControl{*openapiclient.NewCustomFrameworkControl("A1.2", []string{"RulesId_example"})}, "criteria")}, "2"), openapiclient.CustomFrameworkType("custom_framework"))) // CreateCustomFrameworkRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateCustomFramework(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateCustomFramework``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCustomFramework`: CreateCustomFrameworkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateCustomFramework`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCustomFrameworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateCustomFrameworkRequest**](CreateCustomFrameworkRequest.md) |  | 

### Return type

[**CreateCustomFrameworkResponse**](CreateCustomFrameworkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSecurityFilter

> SecurityFilterResponse CreateSecurityFilter(ctx).Body(body).Execute()

Create a security filter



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
	body := *openapiclient.NewSecurityFilterCreateRequest(*openapiclient.NewSecurityFilterCreateData(*openapiclient.NewSecurityFilterCreateAttributes([]openapiclient.SecurityFilterExclusionFilter{*openapiclient.NewSecurityFilterExclusionFilter("Exclude staging", "source:staging")}, openapiclient.SecurityFilterFilteredDataType("logs"), true, "Custom security filter", "service:api"), openapiclient.SecurityFilterType("security_filters"))) // SecurityFilterCreateRequest | The definition of the new security filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateSecurityFilter(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateSecurityFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSecurityFilter`: SecurityFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateSecurityFilter`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSecurityFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityFilterCreateRequest**](SecurityFilterCreateRequest.md) | The definition of the new security filter. | 

### Return type

[**SecurityFilterResponse**](SecurityFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSecurityMonitoringRule

> SecurityMonitoringRuleResponse CreateSecurityMonitoringRule(ctx).Body(body).Execute()

Create a detection rule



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
	body := openapiclient.SecurityMonitoringRuleCreatePayload{CloudConfigurationRuleCreatePayload: openapiclient.NewCloudConfigurationRuleCreatePayload([]openapiclient.CloudConfigurationRuleCaseCreate{*openapiclient.NewCloudConfigurationRuleCaseCreate(openapiclient.SecurityMonitoringRuleSeverity("info"))}, *openapiclient.NewCloudConfigurationRuleComplianceSignalOptions(), true, "#Description
Explanation of the rule.

#Remediation
How to fix the security issue.
", "My security monitoring rule.", *openapiclient.NewCloudConfigurationRuleOptions(*openapiclient.NewCloudConfigurationComplianceRuleOptions()))} // SecurityMonitoringRuleCreatePayload | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateSecurityMonitoringRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSecurityMonitoringRule`: SecurityMonitoringRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringRuleCreatePayload**](SecurityMonitoringRuleCreatePayload.md) |  | 

### Return type

[**SecurityMonitoringRuleResponse**](SecurityMonitoringRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSecurityMonitoringSuppression

> SecurityMonitoringSuppressionResponse CreateSecurityMonitoringSuppression(ctx).Body(body).Execute()

Create a suppression rule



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
	body := *openapiclient.NewSecurityMonitoringSuppressionCreateRequest(*openapiclient.NewSecurityMonitoringSuppressionCreateData(*openapiclient.NewSecurityMonitoringSuppressionCreateAttributes(true, "Custom suppression", "type:log_detection source:cloudtrail"), openapiclient.SecurityMonitoringSuppressionType("suppressions"))) // SecurityMonitoringSuppressionCreateRequest | The definition of the new suppression rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateSecurityMonitoringSuppression(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateSecurityMonitoringSuppression``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSecurityMonitoringSuppression`: SecurityMonitoringSuppressionResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateSecurityMonitoringSuppression`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSecurityMonitoringSuppressionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringSuppressionCreateRequest**](SecurityMonitoringSuppressionCreateRequest.md) | The definition of the new suppression rule. | 

### Return type

[**SecurityMonitoringSuppressionResponse**](SecurityMonitoringSuppressionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateSignalNotificationRule

> NotificationRuleResponse CreateSignalNotificationRule(ctx).Body(body).Execute()

Create a new signal-based notification rule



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
	body := *openapiclient.NewCreateNotificationRuleParameters() // CreateNotificationRuleParameters | The body of the create notification rule request is composed of the rule type and the rule attributes: the rule name, the selectors, the notification targets, and the rule enabled status. 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateSignalNotificationRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateSignalNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSignalNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateSignalNotificationRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSignalNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateNotificationRuleParameters**](CreateNotificationRuleParameters.md) | The body of the create notification rule request is composed of the rule type and the rule attributes: the rule name, the selectors, the notification targets, and the rule enabled status.  | 

### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateVulnerabilityNotificationRule

> NotificationRuleResponse CreateVulnerabilityNotificationRule(ctx).Body(body).Execute()

Create a new vulnerability-based notification rule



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
	body := *openapiclient.NewCreateNotificationRuleParameters() // CreateNotificationRuleParameters | The body of the create notification rule request is composed of the rule type and the rule attributes: the rule name, the selectors, the notification targets, and the rule enabled status. 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.CreateVulnerabilityNotificationRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.CreateVulnerabilityNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateVulnerabilityNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.CreateVulnerabilityNotificationRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateVulnerabilityNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateNotificationRuleParameters**](CreateNotificationRuleParameters.md) | The body of the create notification rule request is composed of the rule type and the rule attributes: the rule name, the selectors, the notification targets, and the rule enabled status.  | 

### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteCustomFramework

> DeleteCustomFrameworkResponse DeleteCustomFramework(ctx, handle, version).Execute()

Delete a custom framework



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
	handle := "handle_example" // string | The framework handle
	version := "version_example" // string | The framework version

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.DeleteCustomFramework(context.Background(), handle, version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteCustomFramework``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCustomFramework`: DeleteCustomFrameworkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.DeleteCustomFramework`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handle** | **string** | The framework handle | 
**version** | **string** | The framework version | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCustomFrameworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**DeleteCustomFrameworkResponse**](DeleteCustomFrameworkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteHistoricalJob

> DeleteHistoricalJob(ctx, jobId).Execute()

Delete an existing job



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
	jobId := "jobId_example" // string | The ID of the job.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.DeleteHistoricalJob(context.Background(), jobId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteHistoricalJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The ID of the job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteHistoricalJobRequest struct via the builder pattern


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


## DeleteSecurityFilter

> DeleteSecurityFilter(ctx, securityFilterId).Execute()

Delete a security filter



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
	securityFilterId := "securityFilterId_example" // string | The ID of the security filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.DeleteSecurityFilter(context.Background(), securityFilterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteSecurityFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**securityFilterId** | **string** | The ID of the security filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSecurityFilterRequest struct via the builder pattern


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


## DeleteSecurityMonitoringRule

> DeleteSecurityMonitoringRule(ctx, ruleId).Execute()

Delete an existing rule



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
	r, err := apiClient.SecurityMonitoringAPI.DeleteSecurityMonitoringRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteSecurityMonitoringRule``: %v\n", err)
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

Other parameters are passed through a pointer to a apiDeleteSecurityMonitoringRuleRequest struct via the builder pattern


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


## DeleteSecurityMonitoringSuppression

> DeleteSecurityMonitoringSuppression(ctx, suppressionId).Execute()

Delete a suppression rule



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
	suppressionId := "suppressionId_example" // string | The ID of the suppression rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.DeleteSecurityMonitoringSuppression(context.Background(), suppressionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteSecurityMonitoringSuppression``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**suppressionId** | **string** | The ID of the suppression rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSecurityMonitoringSuppressionRequest struct via the builder pattern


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


## DeleteSignalNotificationRule

> DeleteSignalNotificationRule(ctx, id).Execute()

Delete a signal-based notification rule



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
	id := "id_example" // string | ID of the notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.DeleteSignalNotificationRule(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteSignalNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSignalNotificationRuleRequest struct via the builder pattern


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


## DeleteVulnerabilityNotificationRule

> DeleteVulnerabilityNotificationRule(ctx, id).Execute()

Delete a vulnerability-based notification rule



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
	id := "id_example" // string | ID of the notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.DeleteVulnerabilityNotificationRule(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.DeleteVulnerabilityNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteVulnerabilityNotificationRuleRequest struct via the builder pattern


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


## EditSecurityMonitoringSignalAssignee

> SecurityMonitoringSignalTriageUpdateResponse EditSecurityMonitoringSignalAssignee(ctx, signalId).Body(body).Execute()

Modify the triage assignee of a security signal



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
	signalId := "signalId_example" // string | The ID of the signal.
	body := *openapiclient.NewSecurityMonitoringSignalAssigneeUpdateRequest(*openapiclient.NewSecurityMonitoringSignalAssigneeUpdateData(*openapiclient.NewSecurityMonitoringSignalAssigneeUpdateAttributes(*openapiclient.NewSecurityMonitoringTriageUser("773b045d-ccf8-4808-bd3b-955ef6a8c940")))) // SecurityMonitoringSignalAssigneeUpdateRequest | Attributes describing the signal update.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.EditSecurityMonitoringSignalAssignee(context.Background(), signalId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.EditSecurityMonitoringSignalAssignee``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditSecurityMonitoringSignalAssignee`: SecurityMonitoringSignalTriageUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.EditSecurityMonitoringSignalAssignee`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signalId** | **string** | The ID of the signal. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditSecurityMonitoringSignalAssigneeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityMonitoringSignalAssigneeUpdateRequest**](SecurityMonitoringSignalAssigneeUpdateRequest.md) | Attributes describing the signal update. | 

### Return type

[**SecurityMonitoringSignalTriageUpdateResponse**](SecurityMonitoringSignalTriageUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditSecurityMonitoringSignalIncidents

> SecurityMonitoringSignalTriageUpdateResponse EditSecurityMonitoringSignalIncidents(ctx, signalId).Body(body).Execute()

Change the related incidents of a security signal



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
	signalId := "signalId_example" // string | The ID of the signal.
	body := *openapiclient.NewSecurityMonitoringSignalIncidentsUpdateRequest(*openapiclient.NewSecurityMonitoringSignalIncidentsUpdateData(*openapiclient.NewSecurityMonitoringSignalIncidentsUpdateAttributes([]int64{int64(2066)}))) // SecurityMonitoringSignalIncidentsUpdateRequest | Attributes describing the signal update.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.EditSecurityMonitoringSignalIncidents(context.Background(), signalId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.EditSecurityMonitoringSignalIncidents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditSecurityMonitoringSignalIncidents`: SecurityMonitoringSignalTriageUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.EditSecurityMonitoringSignalIncidents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signalId** | **string** | The ID of the signal. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditSecurityMonitoringSignalIncidentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityMonitoringSignalIncidentsUpdateRequest**](SecurityMonitoringSignalIncidentsUpdateRequest.md) | Attributes describing the signal update. | 

### Return type

[**SecurityMonitoringSignalTriageUpdateResponse**](SecurityMonitoringSignalTriageUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## EditSecurityMonitoringSignalState

> SecurityMonitoringSignalTriageUpdateResponse EditSecurityMonitoringSignalState(ctx, signalId).Body(body).Execute()

Change the triage state of a security signal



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
	signalId := "signalId_example" // string | The ID of the signal.
	body := *openapiclient.NewSecurityMonitoringSignalStateUpdateRequest(*openapiclient.NewSecurityMonitoringSignalStateUpdateData(*openapiclient.NewSecurityMonitoringSignalStateUpdateAttributes(openapiclient.SecurityMonitoringSignalState("open")))) // SecurityMonitoringSignalStateUpdateRequest | Attributes describing the signal update.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.EditSecurityMonitoringSignalState(context.Background(), signalId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.EditSecurityMonitoringSignalState``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EditSecurityMonitoringSignalState`: SecurityMonitoringSignalTriageUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.EditSecurityMonitoringSignalState`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signalId** | **string** | The ID of the signal. | 

### Other Parameters

Other parameters are passed through a pointer to a apiEditSecurityMonitoringSignalStateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityMonitoringSignalStateUpdateRequest**](SecurityMonitoringSignalStateUpdateRequest.md) | Attributes describing the signal update. | 

### Return type

[**SecurityMonitoringSignalTriageUpdateResponse**](SecurityMonitoringSignalTriageUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCustomFramework

> GetCustomFrameworkResponse GetCustomFramework(ctx, handle, version).Execute()

Get a custom framework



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
	handle := "handle_example" // string | The framework handle
	version := "version_example" // string | The framework version

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetCustomFramework(context.Background(), handle, version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetCustomFramework``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCustomFramework`: GetCustomFrameworkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetCustomFramework`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handle** | **string** | The framework handle | 
**version** | **string** | The framework version | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCustomFrameworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**GetCustomFrameworkResponse**](GetCustomFrameworkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetFinding

> GetFindingResponse GetFinding(ctx, findingId).SnapshotTimestamp(snapshotTimestamp).Execute()

Get a finding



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
	findingId := "findingId_example" // string | The ID of the finding.
	snapshotTimestamp := int64(1678721573794) // int64 | Return the finding for a given snapshot of time (Unix ms). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetFinding(context.Background(), findingId).SnapshotTimestamp(snapshotTimestamp).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetFinding``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFinding`: GetFindingResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetFinding`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**findingId** | **string** | The ID of the finding. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFindingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **snapshotTimestamp** | **int64** | Return the finding for a given snapshot of time (Unix ms). | 

### Return type

[**GetFindingResponse**](GetFindingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHistoricalJob

> HistoricalJobResponse GetHistoricalJob(ctx, jobId).Execute()

Get a job's details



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
	jobId := "jobId_example" // string | The ID of the job.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetHistoricalJob(context.Background(), jobId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetHistoricalJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHistoricalJob`: HistoricalJobResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetHistoricalJob`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The ID of the job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetHistoricalJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HistoricalJobResponse**](HistoricalJobResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetResourceEvaluationFilters

> GetResourceEvaluationFiltersResponse GetResourceEvaluationFilters(ctx).CloudProvider(cloudProvider).AccountId(accountId).SkipCache(skipCache).Execute()

List resource filters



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
	cloudProvider := "cloudProvider_example" // string | Filter resource filters by cloud provider (e.g. aws, gcp, azure). (optional)
	accountId := "accountId_example" // string | Filter resource filters by cloud provider account ID. This parameter is only valid when provider is specified. (optional)
	skipCache := true // bool | Skip cache for resource filters. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetResourceEvaluationFilters(context.Background()).CloudProvider(cloudProvider).AccountId(accountId).SkipCache(skipCache).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetResourceEvaluationFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetResourceEvaluationFilters`: GetResourceEvaluationFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetResourceEvaluationFilters`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetResourceEvaluationFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cloudProvider** | **string** | Filter resource filters by cloud provider (e.g. aws, gcp, azure). | 
 **accountId** | **string** | Filter resource filters by cloud provider account ID. This parameter is only valid when provider is specified. | 
 **skipCache** | **bool** | Skip cache for resource filters. | 

### Return type

[**GetResourceEvaluationFiltersResponse**](GetResourceEvaluationFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRuleVersionHistory

> GetRuleVersionHistoryResponse GetRuleVersionHistory(ctx, ruleId).PageSize(pageSize).PageNumber(pageNumber).Execute()

Get a rule's version history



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
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetRuleVersionHistory(context.Background(), ruleId).PageSize(pageSize).PageNumber(pageNumber).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetRuleVersionHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRuleVersionHistory`: GetRuleVersionHistoryResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetRuleVersionHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRuleVersionHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]

### Return type

[**GetRuleVersionHistoryResponse**](GetRuleVersionHistoryResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSBOM

> GetSBOMResponse GetSBOM(ctx, assetType).FilterAssetName(filterAssetName).FilterRepoDigest(filterRepoDigest).Execute()

Get SBOM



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
	assetType := openapiclient.AssetType("Repository") // AssetType | The type of the asset for the SBOM request.
	filterAssetName := "github.com/datadog/datadog-agent" // string | The name of the asset for the SBOM request.
	filterRepoDigest := "sha256:0ae7da091191787229d321e3638e39c319a97d6e20f927d465b519d699215bf7" // string | The container image `repo_digest` for the SBOM request. When the requested asset type is 'Image', this filter is mandatory. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSBOM(context.Background(), assetType).FilterAssetName(filterAssetName).FilterRepoDigest(filterRepoDigest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSBOM``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSBOM`: GetSBOMResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSBOM`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**assetType** | [**AssetType**](.md) | The type of the asset for the SBOM request. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSBOMRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filterAssetName** | **string** | The name of the asset for the SBOM request. | 
 **filterRepoDigest** | **string** | The container image &#x60;repo_digest&#x60; for the SBOM request. When the requested asset type is &#39;Image&#39;, this filter is mandatory. | 

### Return type

[**GetSBOMResponse**](GetSBOMResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityFilter

> SecurityFilterResponse GetSecurityFilter(ctx, securityFilterId).Execute()

Get a security filter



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
	securityFilterId := "securityFilterId_example" // string | The ID of the security filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityFilter(context.Background(), securityFilterId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityFilter`: SecurityFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**securityFilterId** | **string** | The ID of the security filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityFilterResponse**](SecurityFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityMonitoringHistsignal

> SecurityMonitoringSignalResponse GetSecurityMonitoringHistsignal(ctx, histsignalId).Execute()

Get a hist signal's details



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
	histsignalId := "histsignalId_example" // string | The ID of the historical signal.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityMonitoringHistsignal(context.Background(), histsignalId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityMonitoringHistsignal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityMonitoringHistsignal`: SecurityMonitoringSignalResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityMonitoringHistsignal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**histsignalId** | **string** | The ID of the historical signal. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityMonitoringHistsignalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringSignalResponse**](SecurityMonitoringSignalResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityMonitoringHistsignalsByJobId

> SecurityMonitoringSignalsListResponse GetSecurityMonitoringHistsignalsByJobId(ctx, jobId).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a job's hist signals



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
	jobId := "jobId_example" // string | The ID of the job.
	filterQuery := "security:attack status:high" // string | The search query for security signals. (optional)
	filterFrom := time.Now() // time.Time | The minimum timestamp for requested security signals. (optional)
	filterTo := time.Now() // time.Time | The maximum timestamp for requested security signals. (optional)
	sort := openapiclient.SecurityMonitoringSignalsSort("timestamp") // SecurityMonitoringSignalsSort | The order of the security signals in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | A list of results using the cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | The maximum number of security signals in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityMonitoringHistsignalsByJobId(context.Background(), jobId).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityMonitoringHistsignalsByJobId``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityMonitoringHistsignalsByJobId`: SecurityMonitoringSignalsListResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityMonitoringHistsignalsByJobId`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The ID of the job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityMonitoringHistsignalsByJobIdRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **filterQuery** | **string** | The search query for security signals. | 
 **filterFrom** | **time.Time** | The minimum timestamp for requested security signals. | 
 **filterTo** | **time.Time** | The maximum timestamp for requested security signals. | 
 **sort** | [**SecurityMonitoringSignalsSort**](SecurityMonitoringSignalsSort.md) | The order of the security signals in results. | 
 **pageCursor** | **string** | A list of results using the cursor provided in the previous query. | 
 **pageLimit** | **int32** | The maximum number of security signals in the response. | [default to 10]

### Return type

[**SecurityMonitoringSignalsListResponse**](SecurityMonitoringSignalsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityMonitoringRule

> SecurityMonitoringRuleResponse GetSecurityMonitoringRule(ctx, ruleId).Execute()

Get a rule's details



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
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityMonitoringRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityMonitoringRule`: SecurityMonitoringRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringRuleResponse**](SecurityMonitoringRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityMonitoringSignal

> SecurityMonitoringSignalResponse GetSecurityMonitoringSignal(ctx, signalId).Execute()

Get a signal's details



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
	signalId := "signalId_example" // string | The ID of the signal.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityMonitoringSignal(context.Background(), signalId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityMonitoringSignal``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityMonitoringSignal`: SecurityMonitoringSignalResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityMonitoringSignal`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signalId** | **string** | The ID of the signal. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityMonitoringSignalRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringSignalResponse**](SecurityMonitoringSignalResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSecurityMonitoringSuppression

> SecurityMonitoringSuppressionResponse GetSecurityMonitoringSuppression(ctx, suppressionId).Execute()

Get a suppression rule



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
	suppressionId := "suppressionId_example" // string | The ID of the suppression rule

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSecurityMonitoringSuppression(context.Background(), suppressionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSecurityMonitoringSuppression``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSecurityMonitoringSuppression`: SecurityMonitoringSuppressionResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSecurityMonitoringSuppression`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**suppressionId** | **string** | The ID of the suppression rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSecurityMonitoringSuppressionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringSuppressionResponse**](SecurityMonitoringSuppressionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSignalNotificationRule

> NotificationRuleResponse GetSignalNotificationRule(ctx, id).Execute()

Get details of a signal-based notification rule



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
	id := "id_example" // string | ID of the notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSignalNotificationRule(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSignalNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSignalNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSignalNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSignalNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSignalNotificationRules

> InlineObject GetSignalNotificationRules(ctx).Execute()

Get the list of signal-based notification rules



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
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSignalNotificationRules(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSignalNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSignalNotificationRules`: InlineObject
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSignalNotificationRules`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetSignalNotificationRulesRequest struct via the builder pattern


### Return type

[**InlineObject**](InlineObject.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSuppressionsAffectingFutureRule

> SecurityMonitoringSuppressionsResponse GetSuppressionsAffectingFutureRule(ctx).SecurityMonitoringRuleCreatePayload(securityMonitoringRuleCreatePayload).Execute()

Get suppressions affecting future rule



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
	securityMonitoringRuleCreatePayload := openapiclient.SecurityMonitoringRuleCreatePayload{CloudConfigurationRuleCreatePayload: openapiclient.NewCloudConfigurationRuleCreatePayload([]openapiclient.CloudConfigurationRuleCaseCreate{*openapiclient.NewCloudConfigurationRuleCaseCreate(openapiclient.SecurityMonitoringRuleSeverity("info"))}, *openapiclient.NewCloudConfigurationRuleComplianceSignalOptions(), true, "#Description
Explanation of the rule.

#Remediation
How to fix the security issue.
", "My security monitoring rule.", *openapiclient.NewCloudConfigurationRuleOptions(*openapiclient.NewCloudConfigurationComplianceRuleOptions()))} // SecurityMonitoringRuleCreatePayload | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSuppressionsAffectingFutureRule(context.Background()).SecurityMonitoringRuleCreatePayload(securityMonitoringRuleCreatePayload).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSuppressionsAffectingFutureRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSuppressionsAffectingFutureRule`: SecurityMonitoringSuppressionsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSuppressionsAffectingFutureRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSuppressionsAffectingFutureRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **securityMonitoringRuleCreatePayload** | [**SecurityMonitoringRuleCreatePayload**](SecurityMonitoringRuleCreatePayload.md) |  | 

### Return type

[**SecurityMonitoringSuppressionsResponse**](SecurityMonitoringSuppressionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSuppressionsAffectingRule

> SecurityMonitoringSuppressionsResponse GetSuppressionsAffectingRule(ctx, ruleId).Execute()

Get suppressions affecting a specific rule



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
	resp, r, err := apiClient.SecurityMonitoringAPI.GetSuppressionsAffectingRule(context.Background(), ruleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetSuppressionsAffectingRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSuppressionsAffectingRule`: SecurityMonitoringSuppressionsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetSuppressionsAffectingRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSuppressionsAffectingRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SecurityMonitoringSuppressionsResponse**](SecurityMonitoringSuppressionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVulnerabilityNotificationRule

> NotificationRuleResponse GetVulnerabilityNotificationRule(ctx, id).Execute()

Get details of a vulnerability notification rule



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
	id := "id_example" // string | ID of the notification rule.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.GetVulnerabilityNotificationRule(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetVulnerabilityNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVulnerabilityNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetVulnerabilityNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVulnerabilityNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVulnerabilityNotificationRules

> InlineObject GetVulnerabilityNotificationRules(ctx).Execute()

Get the list of vulnerability notification rules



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
	resp, r, err := apiClient.SecurityMonitoringAPI.GetVulnerabilityNotificationRules(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.GetVulnerabilityNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVulnerabilityNotificationRules`: InlineObject
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.GetVulnerabilityNotificationRules`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetVulnerabilityNotificationRulesRequest struct via the builder pattern


### Return type

[**InlineObject**](InlineObject.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAssetsSBOMs

> ListAssetsSBOMsResponse ListAssetsSBOMs(ctx).PageToken(pageToken).PageNumber(pageNumber).FilterAssetType(filterAssetType).FilterAssetName(filterAssetName).FilterPackageName(filterPackageName).FilterPackageVersion(filterPackageVersion).FilterLicenseName(filterLicenseName).FilterLicenseType(filterLicenseType).Execute()

List assets SBOMs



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
	pageToken := "b82cef018aab81ed1d4bb4xb35xxfc065da7efa685fbcecdbd338f3015e3afabbbfa3a911b4984_721ee28a-zecb-4e45-9960-c42065b574f4" // string | Its value must come from the `links` section of the response of the first request. Do not manually edit it. (optional)
	pageNumber := int64(1) // int64 | The page number to be retrieved. It should be equal to or greater than 1. (optional)
	filterAssetType := openapiclient.AssetType("Repository") // AssetType | The type of the assets for the SBOM request. (optional)
	filterAssetName := "github.com/datadog/datadog-agent" // string | The name of the asset for the SBOM request. (optional)
	filterPackageName := "opentelemetry-api" // string | The name of the component that is a dependency of an asset. (optional)
	filterPackageVersion := "1.33.1" // string | The version of the component that is a dependency of an asset. (optional)
	filterLicenseName := "Apache-2.0" // string | The software license name of the component that is a dependency of an asset. (optional)
	filterLicenseType := openapiclient.SBOMComponentLicenseType("network_strong_copyleft") // SBOMComponentLicenseType | The software license type of the component that is a dependency of an asset. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListAssetsSBOMs(context.Background()).PageToken(pageToken).PageNumber(pageNumber).FilterAssetType(filterAssetType).FilterAssetName(filterAssetName).FilterPackageName(filterPackageName).FilterPackageVersion(filterPackageVersion).FilterLicenseName(filterLicenseName).FilterLicenseType(filterLicenseType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListAssetsSBOMs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAssetsSBOMs`: ListAssetsSBOMsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListAssetsSBOMs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAssetsSBOMsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageToken** | **string** | Its value must come from the &#x60;links&#x60; section of the response of the first request. Do not manually edit it. | 
 **pageNumber** | **int64** | The page number to be retrieved. It should be equal to or greater than 1. | 
 **filterAssetType** | [**AssetType**](AssetType.md) | The type of the assets for the SBOM request. | 
 **filterAssetName** | **string** | The name of the asset for the SBOM request. | 
 **filterPackageName** | **string** | The name of the component that is a dependency of an asset. | 
 **filterPackageVersion** | **string** | The version of the component that is a dependency of an asset. | 
 **filterLicenseName** | **string** | The software license name of the component that is a dependency of an asset. | 
 **filterLicenseType** | [**SBOMComponentLicenseType**](SBOMComponentLicenseType.md) | The software license type of the component that is a dependency of an asset. | 

### Return type

[**ListAssetsSBOMsResponse**](ListAssetsSBOMsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListFindings

> ListFindingsResponse ListFindings(ctx).PageLimit(pageLimit).SnapshotTimestamp(snapshotTimestamp).PageCursor(pageCursor).FilterTags(filterTags).FilterEvaluationChangedAt(filterEvaluationChangedAt).FilterMuted(filterMuted).FilterRuleId(filterRuleId).FilterRuleName(filterRuleName).FilterResourceType(filterResourceType).FilterResourceId(filterResourceId).FilterDiscoveryTimestamp(filterDiscoveryTimestamp).FilterEvaluation(filterEvaluation).FilterStatus(filterStatus).FilterVulnerabilityType(filterVulnerabilityType).DetailedFindings(detailedFindings).Execute()

List findings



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
	pageLimit := int64(50) // int64 | Limit the number of findings returned. Must be <= 1000. (optional) (default to 100)
	snapshotTimestamp := int64(1678721573794) // int64 | Return findings for a given snapshot of time (Unix ms). (optional)
	pageCursor := "eyJhZnRlciI6IkFRQUFBWWJiaEJXQS1OY1dqUUFBQUFCQldXSmlhRUpYUVVGQlJFSktkbTlDTUdaWFRVbDNRVUUiLCJ2YWx1ZXMiOlsiY3JpdGljYWwiXX0=" // string | Return the next page of findings pointed to by the cursor. (optional)
	filterTags := "filter[tags]=cloud_provider:aws&filter[tags]=aws_account:999999999999" // string | Return findings that have these associated tags (repeatable). (optional)
	filterEvaluationChangedAt := ">=1678721573794" // string | Return findings that have changed from pass to fail or vice versa on a specified date (Unix ms) or date range (using comparison operators). (optional)
	filterMuted := true // bool | Set to `true` to return findings that are muted. Set to `false` to return unmuted findings. (optional)
	filterRuleId := "filterRuleId_example" // string | Return findings for the specified rule ID. (optional)
	filterRuleName := "filterRuleName_example" // string | Return findings for the specified rule. (optional)
	filterResourceType := "filterResourceType_example" // string | Return only findings for the specified resource type. (optional)
	filterResourceId := "filterResourceId_example" // string | Return only findings for the specified resource id. (optional)
	filterDiscoveryTimestamp := ">=1678721573794" // string | Return findings that were found on a specified date (Unix ms) or date range (using comparison operators). (optional)
	filterEvaluation := openapiclient.FindingEvaluation("pass") // FindingEvaluation | Return only `pass` or `fail` findings. (optional)
	filterStatus := openapiclient.FindingStatus("critical") // FindingStatus | Return only findings with the specified status. (optional)
	filterVulnerabilityType := []openapiclient.FindingVulnerabilityType{openapiclient.FindingVulnerabilityType("misconfiguration")} // []FindingVulnerabilityType | Return findings that match the selected vulnerability types (repeatable). (optional)
	detailedFindings := false // bool | Return additional fields for some findings. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListFindings(context.Background()).PageLimit(pageLimit).SnapshotTimestamp(snapshotTimestamp).PageCursor(pageCursor).FilterTags(filterTags).FilterEvaluationChangedAt(filterEvaluationChangedAt).FilterMuted(filterMuted).FilterRuleId(filterRuleId).FilterRuleName(filterRuleName).FilterResourceType(filterResourceType).FilterResourceId(filterResourceId).FilterDiscoveryTimestamp(filterDiscoveryTimestamp).FilterEvaluation(filterEvaluation).FilterStatus(filterStatus).FilterVulnerabilityType(filterVulnerabilityType).DetailedFindings(detailedFindings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListFindings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFindings`: ListFindingsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListFindings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListFindingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLimit** | **int64** | Limit the number of findings returned. Must be &lt;&#x3D; 1000. | [default to 100]
 **snapshotTimestamp** | **int64** | Return findings for a given snapshot of time (Unix ms). | 
 **pageCursor** | **string** | Return the next page of findings pointed to by the cursor. | 
 **filterTags** | **string** | Return findings that have these associated tags (repeatable). | 
 **filterEvaluationChangedAt** | **string** | Return findings that have changed from pass to fail or vice versa on a specified date (Unix ms) or date range (using comparison operators). | 
 **filterMuted** | **bool** | Set to &#x60;true&#x60; to return findings that are muted. Set to &#x60;false&#x60; to return unmuted findings. | 
 **filterRuleId** | **string** | Return findings for the specified rule ID. | 
 **filterRuleName** | **string** | Return findings for the specified rule. | 
 **filterResourceType** | **string** | Return only findings for the specified resource type. | 
 **filterResourceId** | **string** | Return only findings for the specified resource id. | 
 **filterDiscoveryTimestamp** | **string** | Return findings that were found on a specified date (Unix ms) or date range (using comparison operators). | 
 **filterEvaluation** | [**FindingEvaluation**](FindingEvaluation.md) | Return only &#x60;pass&#x60; or &#x60;fail&#x60; findings. | 
 **filterStatus** | [**FindingStatus**](FindingStatus.md) | Return only findings with the specified status. | 
 **filterVulnerabilityType** | [**[]FindingVulnerabilityType**](FindingVulnerabilityType.md) | Return findings that match the selected vulnerability types (repeatable). | 
 **detailedFindings** | **bool** | Return additional fields for some findings. | 

### Return type

[**ListFindingsResponse**](ListFindingsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListHistoricalJobs

> ListHistoricalJobsResponse ListHistoricalJobs(ctx).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterQuery(filterQuery).Execute()

List historical jobs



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
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	sort := "status" // string | The order of the jobs in results. (optional)
	filterQuery := "security:attack status:high" // string | Query used to filter items from the fetched list. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListHistoricalJobs(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterQuery(filterQuery).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListHistoricalJobs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListHistoricalJobs`: ListHistoricalJobsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListHistoricalJobs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListHistoricalJobsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sort** | **string** | The order of the jobs in results. | 
 **filterQuery** | **string** | Query used to filter items from the fetched list. | 

### Return type

[**ListHistoricalJobsResponse**](ListHistoricalJobsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSecurityFilters

> SecurityFiltersResponse ListSecurityFilters(ctx).Execute()

Get all security filters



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
	resp, r, err := apiClient.SecurityMonitoringAPI.ListSecurityFilters(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListSecurityFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSecurityFilters`: SecurityFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListSecurityFilters`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListSecurityFiltersRequest struct via the builder pattern


### Return type

[**SecurityFiltersResponse**](SecurityFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSecurityMonitoringHistsignals

> SecurityMonitoringSignalsListResponse ListSecurityMonitoringHistsignals(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

List hist signals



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
	filterQuery := "security:attack status:high" // string | The search query for security signals. (optional)
	filterFrom := time.Now() // time.Time | The minimum timestamp for requested security signals. (optional)
	filterTo := time.Now() // time.Time | The maximum timestamp for requested security signals. (optional)
	sort := openapiclient.SecurityMonitoringSignalsSort("timestamp") // SecurityMonitoringSignalsSort | The order of the security signals in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | A list of results using the cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | The maximum number of security signals in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListSecurityMonitoringHistsignals(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListSecurityMonitoringHistsignals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSecurityMonitoringHistsignals`: SecurityMonitoringSignalsListResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListSecurityMonitoringHistsignals`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSecurityMonitoringHistsignalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | The search query for security signals. | 
 **filterFrom** | **time.Time** | The minimum timestamp for requested security signals. | 
 **filterTo** | **time.Time** | The maximum timestamp for requested security signals. | 
 **sort** | [**SecurityMonitoringSignalsSort**](SecurityMonitoringSignalsSort.md) | The order of the security signals in results. | 
 **pageCursor** | **string** | A list of results using the cursor provided in the previous query. | 
 **pageLimit** | **int32** | The maximum number of security signals in the response. | [default to 10]

### Return type

[**SecurityMonitoringSignalsListResponse**](SecurityMonitoringSignalsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSecurityMonitoringRules

> SecurityMonitoringListRulesResponse ListSecurityMonitoringRules(ctx).PageSize(pageSize).PageNumber(pageNumber).Execute()

List rules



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
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListSecurityMonitoringRules(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListSecurityMonitoringRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSecurityMonitoringRules`: SecurityMonitoringListRulesResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListSecurityMonitoringRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSecurityMonitoringRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]

### Return type

[**SecurityMonitoringListRulesResponse**](SecurityMonitoringListRulesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSecurityMonitoringSignals

> SecurityMonitoringSignalsListResponse ListSecurityMonitoringSignals(ctx).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()

Get a quick list of security signals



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
	filterQuery := "security:attack status:high" // string | The search query for security signals. (optional)
	filterFrom := time.Now() // time.Time | The minimum timestamp for requested security signals. (optional)
	filterTo := time.Now() // time.Time | The maximum timestamp for requested security signals. (optional)
	sort := openapiclient.SecurityMonitoringSignalsSort("timestamp") // SecurityMonitoringSignalsSort | The order of the security signals in results. (optional)
	pageCursor := "eyJzdGFydEF0IjoiQVFBQUFYS2tMS3pPbm40NGV3QUFBQUJCV0V0clRFdDZVbG8zY3pCRmNsbHJiVmxDWlEifQ==" // string | A list of results using the cursor provided in the previous query. (optional)
	pageLimit := int32(25) // int32 | The maximum number of security signals in the response. (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListSecurityMonitoringSignals(context.Background()).FilterQuery(filterQuery).FilterFrom(filterFrom).FilterTo(filterTo).Sort(sort).PageCursor(pageCursor).PageLimit(pageLimit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListSecurityMonitoringSignals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSecurityMonitoringSignals`: SecurityMonitoringSignalsListResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListSecurityMonitoringSignals`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSecurityMonitoringSignalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterQuery** | **string** | The search query for security signals. | 
 **filterFrom** | **time.Time** | The minimum timestamp for requested security signals. | 
 **filterTo** | **time.Time** | The maximum timestamp for requested security signals. | 
 **sort** | [**SecurityMonitoringSignalsSort**](SecurityMonitoringSignalsSort.md) | The order of the security signals in results. | 
 **pageCursor** | **string** | A list of results using the cursor provided in the previous query. | 
 **pageLimit** | **int32** | The maximum number of security signals in the response. | [default to 10]

### Return type

[**SecurityMonitoringSignalsListResponse**](SecurityMonitoringSignalsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListSecurityMonitoringSuppressions

> SecurityMonitoringSuppressionsResponse ListSecurityMonitoringSuppressions(ctx).Execute()

Get all suppression rules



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
	resp, r, err := apiClient.SecurityMonitoringAPI.ListSecurityMonitoringSuppressions(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListSecurityMonitoringSuppressions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSecurityMonitoringSuppressions`: SecurityMonitoringSuppressionsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListSecurityMonitoringSuppressions`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListSecurityMonitoringSuppressionsRequest struct via the builder pattern


### Return type

[**SecurityMonitoringSuppressionsResponse**](SecurityMonitoringSuppressionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListVulnerabilities

> ListVulnerabilitiesResponse ListVulnerabilities(ctx).PageToken(pageToken).PageNumber(pageNumber).FilterType(filterType).FilterCvssBaseScoreOp(filterCvssBaseScoreOp).FilterCvssBaseSeverity(filterCvssBaseSeverity).FilterCvssBaseVector(filterCvssBaseVector).FilterCvssDatadogScoreOp(filterCvssDatadogScoreOp).FilterCvssDatadogSeverity(filterCvssDatadogSeverity).FilterCvssDatadogVector(filterCvssDatadogVector).FilterStatus(filterStatus).FilterTool(filterTool).FilterLibraryName(filterLibraryName).FilterLibraryVersion(filterLibraryVersion).FilterAdvisoryId(filterAdvisoryId).FilterRisksExploitationProbability(filterRisksExploitationProbability).FilterRisksPocExploitAvailable(filterRisksPocExploitAvailable).FilterRisksExploitAvailable(filterRisksExploitAvailable).FilterRisksEpssScoreOp(filterRisksEpssScoreOp).FilterRisksEpssSeverity(filterRisksEpssSeverity).FilterLanguage(filterLanguage).FilterEcosystem(filterEcosystem).FilterCodeLocationLocation(filterCodeLocationLocation).FilterCodeLocationFilePath(filterCodeLocationFilePath).FilterCodeLocationMethod(filterCodeLocationMethod).FilterFixAvailable(filterFixAvailable).FilterRepoDigests(filterRepoDigests).FilterOrigin(filterOrigin).FilterAssetName(filterAssetName).FilterAssetType(filterAssetType).FilterAssetVersionFirst(filterAssetVersionFirst).FilterAssetVersionLast(filterAssetVersionLast).FilterAssetRepositoryUrl(filterAssetRepositoryUrl).FilterAssetRisksInProduction(filterAssetRisksInProduction).FilterAssetRisksUnderAttack(filterAssetRisksUnderAttack).FilterAssetRisksIsPubliclyAccessible(filterAssetRisksIsPubliclyAccessible).FilterAssetRisksHasPrivilegedAccess(filterAssetRisksHasPrivilegedAccess).FilterAssetRisksHasAccessToSensitiveData(filterAssetRisksHasAccessToSensitiveData).FilterAssetEnvironments(filterAssetEnvironments).FilterAssetTeams(filterAssetTeams).FilterAssetArch(filterAssetArch).FilterAssetOperatingSystemName(filterAssetOperatingSystemName).FilterAssetOperatingSystemVersion(filterAssetOperatingSystemVersion).Execute()

List vulnerabilities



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
	pageToken := "b82cef018aab81ed1d4bb4xb35xxfc065da7efa685fbcecdbd338f3015e3afabbbfa3a911b4984_721ee28a-zecb-4e45-9960-c42065b574f4" // string | Its value must come from the `links` section of the response of the first request. Do not manually edit it. (optional)
	pageNumber := int64(1) // int64 | The page number to be retrieved. It should be equal or greater than `1` (optional)
	filterType := openapiclient.VulnerabilityType("AdminConsoleActive") // VulnerabilityType | Filter by vulnerability type. (optional)
	filterCvssBaseScoreOp := float64(5.5) // float64 | Filter by vulnerability base (i.e. from the original advisory) severity score. (optional)
	filterCvssBaseSeverity := openapiclient.VulnerabilitySeverity("Unknown") // VulnerabilitySeverity | Filter by vulnerability base severity. (optional)
	filterCvssBaseVector := "CVSS:3.0/AV:L/AC:L/PR:L/UI:N/S:U/C:N/I:N/A:H" // string | Filter by vulnerability base CVSS vector. (optional)
	filterCvssDatadogScoreOp := float64(4.3) // float64 | Filter by vulnerability Datadog severity score. (optional)
	filterCvssDatadogSeverity := openapiclient.VulnerabilitySeverity("Unknown") // VulnerabilitySeverity | Filter by vulnerability Datadog severity. (optional)
	filterCvssDatadogVector := "CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:N/I:N/A:H/E:U/RL:X/RC:X/CR:X/IR:X/AR:X/MAV:L/MAC:H/MPR:L/MUI:N/MS:U/MC:N/MI:N/MA:H" // string | Filter by vulnerability Datadog CVSS vector. (optional)
	filterStatus := openapiclient.VulnerabilityStatus("Open") // VulnerabilityStatus | Filter by the status of the vulnerability. (optional)
	filterTool := openapiclient.VulnerabilityTool("IAST") // VulnerabilityTool | Filter by the tool of the vulnerability. (optional)
	filterLibraryName := "linux-aws-5.15" // string | Filter by library name. (optional)
	filterLibraryVersion := "5.15.0" // string | Filter by library version. (optional)
	filterAdvisoryId := "TRIVY-CVE-2023-0615" // string | Filter by advisory ID. (optional)
	filterRisksExploitationProbability := false // bool | Filter by exploitation probability. (optional)
	filterRisksPocExploitAvailable := false // bool | Filter by POC exploit availability. (optional)
	filterRisksExploitAvailable := false // bool | Filter by public exploit availability. (optional)
	filterRisksEpssScoreOp := float64(0.00042) // float64 | Filter by vulnerability [EPSS](https://www.first.org/epss/) severity score. (optional)
	filterRisksEpssSeverity := openapiclient.VulnerabilitySeverity("Unknown") // VulnerabilitySeverity | Filter by vulnerability [EPSS](https://www.first.org/epss/) severity. (optional)
	filterLanguage := "ubuntu" // string | Filter by language. (optional)
	filterEcosystem := openapiclient.VulnerabilityEcosystem("PyPI") // VulnerabilityEcosystem | Filter by ecosystem. (optional)
	filterCodeLocationLocation := "com.example.Class:100" // string | Filter by vulnerability location. (optional)
	filterCodeLocationFilePath := "src/Class.java:100" // string | Filter by vulnerability file path. (optional)
	filterCodeLocationMethod := "FooBar" // string | Filter by method. (optional)
	filterFixAvailable := false // bool | Filter by fix availability. (optional)
	filterRepoDigests := "sha256:0ae7da091191787229d321e3638e39c319a97d6e20f927d465b519d699215bf7" // string | Filter by vulnerability `repo_digest` (when the vulnerability is related to `Image` asset). (optional)
	filterOrigin := "agentless-scanner" // string | Filter by origin. (optional)
	filterAssetName := "datadog-agent" // string | Filter by asset name. (optional)
	filterAssetType := openapiclient.AssetType("Repository") // AssetType | Filter by asset type. (optional)
	filterAssetVersionFirst := "v1.15.1" // string | Filter by the first version of the asset this vulnerability has been detected on. (optional)
	filterAssetVersionLast := "v1.15.1" // string | Filter by the last version of the asset this vulnerability has been detected on. (optional)
	filterAssetRepositoryUrl := "github.com/DataDog/datadog-agent.git" // string | Filter by the repository url associated to the asset. (optional)
	filterAssetRisksInProduction := false // bool | Filter whether the asset is in production or not. (optional)
	filterAssetRisksUnderAttack := false // bool | Filter whether the asset is under attack or not. (optional)
	filterAssetRisksIsPubliclyAccessible := false // bool | Filter whether the asset is publicly accessible or not. (optional)
	filterAssetRisksHasPrivilegedAccess := false // bool | Filter whether the asset is publicly accessible or not. (optional)
	filterAssetRisksHasAccessToSensitiveData := false // bool | Filter whether the asset  has access to sensitive data or not. (optional)
	filterAssetEnvironments := "staging" // string | Filter by asset environments. (optional)
	filterAssetTeams := "compute" // string | Filter by asset teams. (optional)
	filterAssetArch := "arm64" // string | Filter by asset architecture. (optional)
	filterAssetOperatingSystemName := "ubuntu" // string | Filter by asset operating system name. (optional)
	filterAssetOperatingSystemVersion := "24.04" // string | Filter by asset operating system version. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListVulnerabilities(context.Background()).PageToken(pageToken).PageNumber(pageNumber).FilterType(filterType).FilterCvssBaseScoreOp(filterCvssBaseScoreOp).FilterCvssBaseSeverity(filterCvssBaseSeverity).FilterCvssBaseVector(filterCvssBaseVector).FilterCvssDatadogScoreOp(filterCvssDatadogScoreOp).FilterCvssDatadogSeverity(filterCvssDatadogSeverity).FilterCvssDatadogVector(filterCvssDatadogVector).FilterStatus(filterStatus).FilterTool(filterTool).FilterLibraryName(filterLibraryName).FilterLibraryVersion(filterLibraryVersion).FilterAdvisoryId(filterAdvisoryId).FilterRisksExploitationProbability(filterRisksExploitationProbability).FilterRisksPocExploitAvailable(filterRisksPocExploitAvailable).FilterRisksExploitAvailable(filterRisksExploitAvailable).FilterRisksEpssScoreOp(filterRisksEpssScoreOp).FilterRisksEpssSeverity(filterRisksEpssSeverity).FilterLanguage(filterLanguage).FilterEcosystem(filterEcosystem).FilterCodeLocationLocation(filterCodeLocationLocation).FilterCodeLocationFilePath(filterCodeLocationFilePath).FilterCodeLocationMethod(filterCodeLocationMethod).FilterFixAvailable(filterFixAvailable).FilterRepoDigests(filterRepoDigests).FilterOrigin(filterOrigin).FilterAssetName(filterAssetName).FilterAssetType(filterAssetType).FilterAssetVersionFirst(filterAssetVersionFirst).FilterAssetVersionLast(filterAssetVersionLast).FilterAssetRepositoryUrl(filterAssetRepositoryUrl).FilterAssetRisksInProduction(filterAssetRisksInProduction).FilterAssetRisksUnderAttack(filterAssetRisksUnderAttack).FilterAssetRisksIsPubliclyAccessible(filterAssetRisksIsPubliclyAccessible).FilterAssetRisksHasPrivilegedAccess(filterAssetRisksHasPrivilegedAccess).FilterAssetRisksHasAccessToSensitiveData(filterAssetRisksHasAccessToSensitiveData).FilterAssetEnvironments(filterAssetEnvironments).FilterAssetTeams(filterAssetTeams).FilterAssetArch(filterAssetArch).FilterAssetOperatingSystemName(filterAssetOperatingSystemName).FilterAssetOperatingSystemVersion(filterAssetOperatingSystemVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListVulnerabilities``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListVulnerabilities`: ListVulnerabilitiesResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListVulnerabilities`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListVulnerabilitiesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageToken** | **string** | Its value must come from the &#x60;links&#x60; section of the response of the first request. Do not manually edit it. | 
 **pageNumber** | **int64** | The page number to be retrieved. It should be equal or greater than &#x60;1&#x60; | 
 **filterType** | [**VulnerabilityType**](VulnerabilityType.md) | Filter by vulnerability type. | 
 **filterCvssBaseScoreOp** | **float64** | Filter by vulnerability base (i.e. from the original advisory) severity score. | 
 **filterCvssBaseSeverity** | [**VulnerabilitySeverity**](VulnerabilitySeverity.md) | Filter by vulnerability base severity. | 
 **filterCvssBaseVector** | **string** | Filter by vulnerability base CVSS vector. | 
 **filterCvssDatadogScoreOp** | **float64** | Filter by vulnerability Datadog severity score. | 
 **filterCvssDatadogSeverity** | [**VulnerabilitySeverity**](VulnerabilitySeverity.md) | Filter by vulnerability Datadog severity. | 
 **filterCvssDatadogVector** | **string** | Filter by vulnerability Datadog CVSS vector. | 
 **filterStatus** | [**VulnerabilityStatus**](VulnerabilityStatus.md) | Filter by the status of the vulnerability. | 
 **filterTool** | [**VulnerabilityTool**](VulnerabilityTool.md) | Filter by the tool of the vulnerability. | 
 **filterLibraryName** | **string** | Filter by library name. | 
 **filterLibraryVersion** | **string** | Filter by library version. | 
 **filterAdvisoryId** | **string** | Filter by advisory ID. | 
 **filterRisksExploitationProbability** | **bool** | Filter by exploitation probability. | 
 **filterRisksPocExploitAvailable** | **bool** | Filter by POC exploit availability. | 
 **filterRisksExploitAvailable** | **bool** | Filter by public exploit availability. | 
 **filterRisksEpssScoreOp** | **float64** | Filter by vulnerability [EPSS](https://www.first.org/epss/) severity score. | 
 **filterRisksEpssSeverity** | [**VulnerabilitySeverity**](VulnerabilitySeverity.md) | Filter by vulnerability [EPSS](https://www.first.org/epss/) severity. | 
 **filterLanguage** | **string** | Filter by language. | 
 **filterEcosystem** | [**VulnerabilityEcosystem**](VulnerabilityEcosystem.md) | Filter by ecosystem. | 
 **filterCodeLocationLocation** | **string** | Filter by vulnerability location. | 
 **filterCodeLocationFilePath** | **string** | Filter by vulnerability file path. | 
 **filterCodeLocationMethod** | **string** | Filter by method. | 
 **filterFixAvailable** | **bool** | Filter by fix availability. | 
 **filterRepoDigests** | **string** | Filter by vulnerability &#x60;repo_digest&#x60; (when the vulnerability is related to &#x60;Image&#x60; asset). | 
 **filterOrigin** | **string** | Filter by origin. | 
 **filterAssetName** | **string** | Filter by asset name. | 
 **filterAssetType** | [**AssetType**](AssetType.md) | Filter by asset type. | 
 **filterAssetVersionFirst** | **string** | Filter by the first version of the asset this vulnerability has been detected on. | 
 **filterAssetVersionLast** | **string** | Filter by the last version of the asset this vulnerability has been detected on. | 
 **filterAssetRepositoryUrl** | **string** | Filter by the repository url associated to the asset. | 
 **filterAssetRisksInProduction** | **bool** | Filter whether the asset is in production or not. | 
 **filterAssetRisksUnderAttack** | **bool** | Filter whether the asset is under attack or not. | 
 **filterAssetRisksIsPubliclyAccessible** | **bool** | Filter whether the asset is publicly accessible or not. | 
 **filterAssetRisksHasPrivilegedAccess** | **bool** | Filter whether the asset is publicly accessible or not. | 
 **filterAssetRisksHasAccessToSensitiveData** | **bool** | Filter whether the asset  has access to sensitive data or not. | 
 **filterAssetEnvironments** | **string** | Filter by asset environments. | 
 **filterAssetTeams** | **string** | Filter by asset teams. | 
 **filterAssetArch** | **string** | Filter by asset architecture. | 
 **filterAssetOperatingSystemName** | **string** | Filter by asset operating system name. | 
 **filterAssetOperatingSystemVersion** | **string** | Filter by asset operating system version. | 

### Return type

[**ListVulnerabilitiesResponse**](ListVulnerabilitiesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListVulnerableAssets

> ListVulnerableAssetsResponse ListVulnerableAssets(ctx).PageToken(pageToken).PageNumber(pageNumber).FilterName(filterName).FilterType(filterType).FilterVersionFirst(filterVersionFirst).FilterVersionLast(filterVersionLast).FilterRepositoryUrl(filterRepositoryUrl).FilterRisksInProduction(filterRisksInProduction).FilterRisksUnderAttack(filterRisksUnderAttack).FilterRisksIsPubliclyAccessible(filterRisksIsPubliclyAccessible).FilterRisksHasPrivilegedAccess(filterRisksHasPrivilegedAccess).FilterRisksHasAccessToSensitiveData(filterRisksHasAccessToSensitiveData).FilterEnvironments(filterEnvironments).FilterTeams(filterTeams).FilterArch(filterArch).FilterOperatingSystemName(filterOperatingSystemName).FilterOperatingSystemVersion(filterOperatingSystemVersion).Execute()

List vulnerable assets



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
	pageToken := "b82cef018aab81ed1d4bb4xb35xxfc065da7efa685fbcecdbd338f3015e3afabbbfa3a911b4984_721ee28a-zecb-4e45-9960-c42065b574f4" // string | Its value must come from the `links` section of the response of the first request. Do not manually edit it. (optional)
	pageNumber := int64(1) // int64 | The page number to be retrieved. It should be equal or greater than `1` (optional)
	filterName := "datadog-agent" // string | Filter by name. (optional)
	filterType := openapiclient.AssetType("Repository") // AssetType | Filter by type. (optional)
	filterVersionFirst := "v1.15.1" // string | Filter by the first version of the asset since it has been vulnerable. (optional)
	filterVersionLast := "v1.15.1" // string | Filter by the last detected version of the asset. (optional)
	filterRepositoryUrl := "github.com/DataDog/datadog-agent.git" // string | Filter by the repository url associated to the asset. (optional)
	filterRisksInProduction := false // bool | Filter whether the asset is in production or not. (optional)
	filterRisksUnderAttack := false // bool | Filter whether the asset (Service) is under attack or not. (optional)
	filterRisksIsPubliclyAccessible := false // bool | Filter whether the asset (Host) is publicly accessible or not. (optional)
	filterRisksHasPrivilegedAccess := false // bool | Filter whether the asset (Host) has privileged access or not. (optional)
	filterRisksHasAccessToSensitiveData := false // bool | Filter whether the asset (Host)  has access to sensitive data or not. (optional)
	filterEnvironments := "staging" // string | Filter by environment. (optional)
	filterTeams := "compute" // string | Filter by teams. (optional)
	filterArch := "arm64" // string | Filter by architecture. (optional)
	filterOperatingSystemName := "ubuntu" // string | Filter by operating system name. (optional)
	filterOperatingSystemVersion := "24.04" // string | Filter by operating system version. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.ListVulnerableAssets(context.Background()).PageToken(pageToken).PageNumber(pageNumber).FilterName(filterName).FilterType(filterType).FilterVersionFirst(filterVersionFirst).FilterVersionLast(filterVersionLast).FilterRepositoryUrl(filterRepositoryUrl).FilterRisksInProduction(filterRisksInProduction).FilterRisksUnderAttack(filterRisksUnderAttack).FilterRisksIsPubliclyAccessible(filterRisksIsPubliclyAccessible).FilterRisksHasPrivilegedAccess(filterRisksHasPrivilegedAccess).FilterRisksHasAccessToSensitiveData(filterRisksHasAccessToSensitiveData).FilterEnvironments(filterEnvironments).FilterTeams(filterTeams).FilterArch(filterArch).FilterOperatingSystemName(filterOperatingSystemName).FilterOperatingSystemVersion(filterOperatingSystemVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ListVulnerableAssets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListVulnerableAssets`: ListVulnerableAssetsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.ListVulnerableAssets`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListVulnerableAssetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageToken** | **string** | Its value must come from the &#x60;links&#x60; section of the response of the first request. Do not manually edit it. | 
 **pageNumber** | **int64** | The page number to be retrieved. It should be equal or greater than &#x60;1&#x60; | 
 **filterName** | **string** | Filter by name. | 
 **filterType** | [**AssetType**](AssetType.md) | Filter by type. | 
 **filterVersionFirst** | **string** | Filter by the first version of the asset since it has been vulnerable. | 
 **filterVersionLast** | **string** | Filter by the last detected version of the asset. | 
 **filterRepositoryUrl** | **string** | Filter by the repository url associated to the asset. | 
 **filterRisksInProduction** | **bool** | Filter whether the asset is in production or not. | 
 **filterRisksUnderAttack** | **bool** | Filter whether the asset (Service) is under attack or not. | 
 **filterRisksIsPubliclyAccessible** | **bool** | Filter whether the asset (Host) is publicly accessible or not. | 
 **filterRisksHasPrivilegedAccess** | **bool** | Filter whether the asset (Host) has privileged access or not. | 
 **filterRisksHasAccessToSensitiveData** | **bool** | Filter whether the asset (Host)  has access to sensitive data or not. | 
 **filterEnvironments** | **string** | Filter by environment. | 
 **filterTeams** | **string** | Filter by teams. | 
 **filterArch** | **string** | Filter by architecture. | 
 **filterOperatingSystemName** | **string** | Filter by operating system name. | 
 **filterOperatingSystemVersion** | **string** | Filter by operating system version. | 

### Return type

[**ListVulnerableAssetsResponse**](ListVulnerableAssetsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MuteFindings

> BulkMuteFindingsResponse MuteFindings(ctx).Body(body).Execute()

Mute or unmute a batch of findings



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
	body := *openapiclient.NewBulkMuteFindingsRequest(*openapiclient.NewBulkMuteFindingsRequestData(*openapiclient.NewBulkMuteFindingsRequestAttributes(*openapiclient.NewBulkMuteFindingsRequestProperties(true, openapiclient.FindingMuteReason("PENDING_FIX"))), "dbe5f567-192b-4404-b908-29b70e1c9f76", *openapiclient.NewBulkMuteFindingsRequestMeta(), openapiclient.FindingType("finding"))) // BulkMuteFindingsRequest | ### Attributes  All findings are updated with the same attributes. The request body must include at least two attributes: `muted` and `reason`. The allowed reasons depend on whether the finding is being muted or unmuted:   - To mute a finding: `PENDING_FIX`, `FALSE_POSITIVE`, `ACCEPTED_RISK`, `OTHER`.   - To unmute a finding : `NO_PENDING_FIX`, `HUMAN_ERROR`, `NO_LONGER_ACCEPTED_RISK`, `OTHER`.  ### Meta  The request body must include a list of the finding IDs to be updated. 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.MuteFindings(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.MuteFindings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MuteFindings`: BulkMuteFindingsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.MuteFindings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMuteFindingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**BulkMuteFindingsRequest**](BulkMuteFindingsRequest.md) | ### Attributes  All findings are updated with the same attributes. The request body must include at least two attributes: &#x60;muted&#x60; and &#x60;reason&#x60;. The allowed reasons depend on whether the finding is being muted or unmuted:   - To mute a finding: &#x60;PENDING_FIX&#x60;, &#x60;FALSE_POSITIVE&#x60;, &#x60;ACCEPTED_RISK&#x60;, &#x60;OTHER&#x60;.   - To unmute a finding : &#x60;NO_PENDING_FIX&#x60;, &#x60;HUMAN_ERROR&#x60;, &#x60;NO_LONGER_ACCEPTED_RISK&#x60;, &#x60;OTHER&#x60;.  ### Meta  The request body must include a list of the finding IDs to be updated.  | 

### Return type

[**BulkMuteFindingsResponse**](BulkMuteFindingsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PatchSignalNotificationRule

> NotificationRuleResponse PatchSignalNotificationRule(ctx, id).Body(body).Execute()

Patch a signal-based notification rule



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
	id := "id_example" // string | ID of the notification rule.
	body := *openapiclient.NewPatchNotificationRuleParameters() // PatchNotificationRuleParameters | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.PatchSignalNotificationRule(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.PatchSignalNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PatchSignalNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.PatchSignalNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPatchSignalNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchNotificationRuleParameters**](PatchNotificationRuleParameters.md) |  | 

### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PatchVulnerabilityNotificationRule

> NotificationRuleResponse PatchVulnerabilityNotificationRule(ctx, id).Body(body).Execute()

Patch a vulnerability-based notification rule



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
	id := "id_example" // string | ID of the notification rule.
	body := *openapiclient.NewPatchNotificationRuleParameters() // PatchNotificationRuleParameters | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.PatchVulnerabilityNotificationRule(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.PatchVulnerabilityNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PatchVulnerabilityNotificationRule`: NotificationRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.PatchVulnerabilityNotificationRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | ID of the notification rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPatchVulnerabilityNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchNotificationRuleParameters**](PatchNotificationRuleParameters.md) |  | 

### Return type

[**NotificationRuleResponse**](NotificationRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RunHistoricalJob

> JobCreateResponse RunHistoricalJob(ctx).Body(body).Execute()

Run a historical job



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
	body := *openapiclient.NewRunHistoricalJobRequest() // RunHistoricalJobRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.RunHistoricalJob(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.RunHistoricalJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RunHistoricalJob`: JobCreateResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.RunHistoricalJob`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRunHistoricalJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RunHistoricalJobRequest**](RunHistoricalJobRequest.md) |  | 

### Return type

[**JobCreateResponse**](JobCreateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchSecurityMonitoringHistsignals

> SecurityMonitoringSignalsListResponse SearchSecurityMonitoringHistsignals(ctx).SecurityMonitoringSignalListRequest(securityMonitoringSignalListRequest).Execute()

Search hist signals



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
	securityMonitoringSignalListRequest := *openapiclient.NewSecurityMonitoringSignalListRequest() // SecurityMonitoringSignalListRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.SearchSecurityMonitoringHistsignals(context.Background()).SecurityMonitoringSignalListRequest(securityMonitoringSignalListRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.SearchSecurityMonitoringHistsignals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchSecurityMonitoringHistsignals`: SecurityMonitoringSignalsListResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.SearchSecurityMonitoringHistsignals`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchSecurityMonitoringHistsignalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **securityMonitoringSignalListRequest** | [**SecurityMonitoringSignalListRequest**](SecurityMonitoringSignalListRequest.md) |  | 

### Return type

[**SecurityMonitoringSignalsListResponse**](SecurityMonitoringSignalsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchSecurityMonitoringSignals

> SecurityMonitoringSignalsListResponse SearchSecurityMonitoringSignals(ctx).Body(body).Execute()

Get a list of security signals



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
	body := *openapiclient.NewSecurityMonitoringSignalListRequest() // SecurityMonitoringSignalListRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.SearchSecurityMonitoringSignals(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.SearchSecurityMonitoringSignals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchSecurityMonitoringSignals`: SecurityMonitoringSignalsListResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.SearchSecurityMonitoringSignals`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchSecurityMonitoringSignalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringSignalListRequest**](SecurityMonitoringSignalListRequest.md) |  | 

### Return type

[**SecurityMonitoringSignalsListResponse**](SecurityMonitoringSignalsListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TestExistingSecurityMonitoringRule

> SecurityMonitoringRuleTestResponse TestExistingSecurityMonitoringRule(ctx, ruleId).Body(body).Execute()

Test an existing rule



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
	body := *openapiclient.NewSecurityMonitoringRuleTestRequest() // SecurityMonitoringRuleTestRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.TestExistingSecurityMonitoringRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.TestExistingSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TestExistingSecurityMonitoringRule`: SecurityMonitoringRuleTestResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.TestExistingSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiTestExistingSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityMonitoringRuleTestRequest**](SecurityMonitoringRuleTestRequest.md) |  | 

### Return type

[**SecurityMonitoringRuleTestResponse**](SecurityMonitoringRuleTestResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TestSecurityMonitoringRule

> SecurityMonitoringRuleTestResponse TestSecurityMonitoringRule(ctx).Body(body).Execute()

Test a rule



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
	body := *openapiclient.NewSecurityMonitoringRuleTestRequest() // SecurityMonitoringRuleTestRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.TestSecurityMonitoringRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.TestSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TestSecurityMonitoringRule`: SecurityMonitoringRuleTestResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.TestSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTestSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringRuleTestRequest**](SecurityMonitoringRuleTestRequest.md) |  | 

### Return type

[**SecurityMonitoringRuleTestResponse**](SecurityMonitoringRuleTestResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateCustomFramework

> UpdateCustomFrameworkResponse UpdateCustomFramework(ctx, handle, version).Body(body).Execute()

Update a custom framework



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
	handle := "handle_example" // string | The framework handle
	version := "version_example" // string | The framework version
	body := *openapiclient.NewUpdateCustomFrameworkRequest(*openapiclient.NewCustomFrameworkData(*openapiclient.NewCustomFrameworkDataAttributes("sec2", "security-framework", []openapiclient.CustomFrameworkRequirement{*openapiclient.NewCustomFrameworkRequirement([]openapiclient.CustomFrameworkControl{*openapiclient.NewCustomFrameworkControl("A1.2", []string{"RulesId_example"})}, "criteria")}, "2"), openapiclient.CustomFrameworkType("custom_framework"))) // UpdateCustomFrameworkRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.UpdateCustomFramework(context.Background(), handle, version).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.UpdateCustomFramework``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateCustomFramework`: UpdateCustomFrameworkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.UpdateCustomFramework`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**handle** | **string** | The framework handle | 
**version** | **string** | The framework version | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateCustomFrameworkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UpdateCustomFrameworkRequest**](UpdateCustomFrameworkRequest.md) |  | 

### Return type

[**UpdateCustomFrameworkResponse**](UpdateCustomFrameworkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateResourceEvaluationFilters

> UpdateResourceEvaluationFiltersResponse UpdateResourceEvaluationFilters(ctx).Body(body).Execute()

Update resource filters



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
	body := *openapiclient.NewUpdateResourceEvaluationFiltersRequest(*openapiclient.NewUpdateResourceEvaluationFiltersRequestData(*openapiclient.NewResourceFilterAttributes(map[string]map[string][]string{"key": map[string][]string{"key": []string{"environment:production"}}}), openapiclient.ResourceFilterRequestType("csm_resource_filter"))) // UpdateResourceEvaluationFiltersRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.UpdateResourceEvaluationFilters(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.UpdateResourceEvaluationFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateResourceEvaluationFilters`: UpdateResourceEvaluationFiltersResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.UpdateResourceEvaluationFilters`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateResourceEvaluationFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**UpdateResourceEvaluationFiltersRequest**](UpdateResourceEvaluationFiltersRequest.md) |  | 

### Return type

[**UpdateResourceEvaluationFiltersResponse**](UpdateResourceEvaluationFiltersResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateSecurityFilter

> SecurityFilterResponse UpdateSecurityFilter(ctx, securityFilterId).Body(body).Execute()

Update a security filter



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
	securityFilterId := "securityFilterId_example" // string | The ID of the security filter.
	body := *openapiclient.NewSecurityFilterUpdateRequest(*openapiclient.NewSecurityFilterUpdateData(*openapiclient.NewSecurityFilterUpdateAttributes(), openapiclient.SecurityFilterType("security_filters"))) // SecurityFilterUpdateRequest | New definition of the security filter.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.UpdateSecurityFilter(context.Background(), securityFilterId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.UpdateSecurityFilter``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSecurityFilter`: SecurityFilterResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.UpdateSecurityFilter`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**securityFilterId** | **string** | The ID of the security filter. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSecurityFilterRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityFilterUpdateRequest**](SecurityFilterUpdateRequest.md) | New definition of the security filter. | 

### Return type

[**SecurityFilterResponse**](SecurityFilterResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateSecurityMonitoringRule

> SecurityMonitoringRuleResponse UpdateSecurityMonitoringRule(ctx, ruleId).Body(body).Execute()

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
	body := *openapiclient.NewSecurityMonitoringRuleUpdatePayload() // SecurityMonitoringRuleUpdatePayload | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.UpdateSecurityMonitoringRule(context.Background(), ruleId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.UpdateSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSecurityMonitoringRule`: SecurityMonitoringRuleResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.UpdateSecurityMonitoringRule`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleId** | **string** | The ID of the rule. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SecurityMonitoringRuleUpdatePayload**](SecurityMonitoringRuleUpdatePayload.md) |  | 

### Return type

[**SecurityMonitoringRuleResponse**](SecurityMonitoringRuleResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateSecurityMonitoringSuppression

> SecurityMonitoringSuppressionResponse UpdateSecurityMonitoringSuppression(ctx, suppressionId).SecurityMonitoringSuppressionUpdateRequest(securityMonitoringSuppressionUpdateRequest).Execute()

Update a suppression rule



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
	suppressionId := "suppressionId_example" // string | The ID of the suppression rule
	securityMonitoringSuppressionUpdateRequest := *openapiclient.NewSecurityMonitoringSuppressionUpdateRequest(*openapiclient.NewSecurityMonitoringSuppressionUpdateData(*openapiclient.NewSecurityMonitoringSuppressionUpdateAttributes(), openapiclient.SecurityMonitoringSuppressionType("suppressions"))) // SecurityMonitoringSuppressionUpdateRequest | New definition of the suppression rule. Supports partial updates.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurityMonitoringAPI.UpdateSecurityMonitoringSuppression(context.Background(), suppressionId).SecurityMonitoringSuppressionUpdateRequest(securityMonitoringSuppressionUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.UpdateSecurityMonitoringSuppression``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSecurityMonitoringSuppression`: SecurityMonitoringSuppressionResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringAPI.UpdateSecurityMonitoringSuppression`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**suppressionId** | **string** | The ID of the suppression rule | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSecurityMonitoringSuppressionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **securityMonitoringSuppressionUpdateRequest** | [**SecurityMonitoringSuppressionUpdateRequest**](SecurityMonitoringSuppressionUpdateRequest.md) | New definition of the suppression rule. Supports partial updates. | 

### Return type

[**SecurityMonitoringSuppressionResponse**](SecurityMonitoringSuppressionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateSecurityMonitoringRule

> ValidateSecurityMonitoringRule(ctx).Body(body).Execute()

Validate a detection rule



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
	body := openapiclient.SecurityMonitoringRuleValidatePayload{CloudConfigurationRulePayload: openapiclient.NewCloudConfigurationRulePayload([]openapiclient.CloudConfigurationRuleCaseCreate{*openapiclient.NewCloudConfigurationRuleCaseCreate(openapiclient.SecurityMonitoringRuleSeverity("info"))}, *openapiclient.NewCloudConfigurationRuleComplianceSignalOptions(), true, "#Description
Explanation of the rule.

#Remediation
How to fix the security issue.
", "My security monitoring rule.", *openapiclient.NewCloudConfigurationRuleOptions(*openapiclient.NewCloudConfigurationComplianceRuleOptions()))} // SecurityMonitoringRuleValidatePayload | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.ValidateSecurityMonitoringRule(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ValidateSecurityMonitoringRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiValidateSecurityMonitoringRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringRuleValidatePayload**](SecurityMonitoringRuleValidatePayload.md) |  | 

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


## ValidateSecurityMonitoringSuppression

> ValidateSecurityMonitoringSuppression(ctx).Body(body).Execute()

Validate a suppression rule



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
	body := *openapiclient.NewSecurityMonitoringSuppressionCreateRequest(*openapiclient.NewSecurityMonitoringSuppressionCreateData(*openapiclient.NewSecurityMonitoringSuppressionCreateAttributes(true, "Custom suppression", "type:log_detection source:cloudtrail"), openapiclient.SecurityMonitoringSuppressionType("suppressions"))) // SecurityMonitoringSuppressionCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurityMonitoringAPI.ValidateSecurityMonitoringSuppression(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringAPI.ValidateSecurityMonitoringSuppression``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiValidateSecurityMonitoringSuppressionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SecurityMonitoringSuppressionCreateRequest**](SecurityMonitoringSuppressionCreateRequest.md) |  | 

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

