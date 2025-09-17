# \UsageMeteringAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetActiveBillingDimensions**](UsageMeteringAPI.md#GetActiveBillingDimensions) | **Get** /api/v2/cost_by_tag/active_billing_dimensions | Get active billing dimensions for cost attribution
[**GetBillingDimensionMapping**](UsageMeteringAPI.md#GetBillingDimensionMapping) | **Get** /api/v2/usage/billing_dimension_mapping | Get billing dimension mapping for usage endpoints
[**GetCostByOrg**](UsageMeteringAPI.md#GetCostByOrg) | **Get** /api/v2/usage/cost_by_org | Get cost across multi-org account
[**GetEstimatedCostByOrg**](UsageMeteringAPI.md#GetEstimatedCostByOrg) | **Get** /api/v2/usage/estimated_cost | Get estimated cost across your account
[**GetHistoricalCostByOrg**](UsageMeteringAPI.md#GetHistoricalCostByOrg) | **Get** /api/v2/usage/historical_cost | Get historical cost across your account
[**GetHourlyUsage**](UsageMeteringAPI.md#GetHourlyUsage) | **Get** /api/v2/usage/hourly_usage | Get hourly usage by product family
[**GetMonthlyCostAttribution**](UsageMeteringAPI.md#GetMonthlyCostAttribution) | **Get** /api/v2/cost_by_tag/monthly_cost_attribution | Get Monthly Cost Attribution
[**GetProjectedCost**](UsageMeteringAPI.md#GetProjectedCost) | **Get** /api/v2/usage/projected_cost | Get projected cost across your account
[**GetUsageApplicationSecurityMonitoring**](UsageMeteringAPI.md#GetUsageApplicationSecurityMonitoring) | **Get** /api/v2/usage/application_security | Get hourly usage for application security
[**GetUsageLambdaTracedInvocations**](UsageMeteringAPI.md#GetUsageLambdaTracedInvocations) | **Get** /api/v2/usage/lambda_traced_invocations | Get hourly usage for Lambda traced invocations
[**GetUsageObservabilityPipelines**](UsageMeteringAPI.md#GetUsageObservabilityPipelines) | **Get** /api/v2/usage/observability_pipelines | Get hourly usage for observability pipelines



## GetActiveBillingDimensions

> ActiveBillingDimensionsResponse GetActiveBillingDimensions(ctx).Execute()

Get active billing dimensions for cost attribution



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
	resp, r, err := apiClient.UsageMeteringAPI.GetActiveBillingDimensions(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetActiveBillingDimensions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetActiveBillingDimensions`: ActiveBillingDimensionsResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetActiveBillingDimensions`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetActiveBillingDimensionsRequest struct via the builder pattern


### Return type

[**ActiveBillingDimensionsResponse**](ActiveBillingDimensionsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBillingDimensionMapping

> BillingDimensionsMappingResponse GetBillingDimensionMapping(ctx).FilterMonth(filterMonth).FilterView(filterView).Execute()

Get billing dimension mapping for usage endpoints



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
	filterMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, and for mappings beginning this month. Defaults to the current month. (optional)
	filterView := "filterView_example" // string | String to specify whether to retrieve active billing dimension mappings for the contract or for all available mappings. Allowed views have the string `active` or `all`. Defaults to `active`. (optional) (default to "active")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetBillingDimensionMapping(context.Background()).FilterMonth(filterMonth).FilterView(filterView).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetBillingDimensionMapping``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBillingDimensionMapping`: BillingDimensionsMappingResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetBillingDimensionMapping`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetBillingDimensionMappingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, and for mappings beginning this month. Defaults to the current month. | 
 **filterView** | **string** | String to specify whether to retrieve active billing dimension mappings for the contract or for all available mappings. Allowed views have the string &#x60;active&#x60; or &#x60;all&#x60;. Defaults to &#x60;active&#x60;. | [default to &quot;active&quot;]

### Return type

[**BillingDimensionsMappingResponse**](BillingDimensionsMappingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCostByOrg

> CostByOrgResponse GetCostByOrg(ctx).StartMonth(startMonth).EndMonth(endMonth).Execute()

Get cost across multi-org account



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
	startMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost beginning this month.
	endMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost ending this month. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetCostByOrg(context.Background()).StartMonth(startMonth).EndMonth(endMonth).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetCostByOrg``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCostByOrg`: CostByOrgResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetCostByOrg`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetCostByOrgRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost beginning this month. | 
 **endMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost ending this month. | 

### Return type

[**CostByOrgResponse**](CostByOrgResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetEstimatedCostByOrg

> CostByOrgResponse GetEstimatedCostByOrg(ctx).View(view).StartMonth(startMonth).EndMonth(endMonth).StartDate(startDate).EndDate(endDate).IncludeConnectedAccounts(includeConnectedAccounts).Execute()

Get estimated cost across your account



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
	view := "view_example" // string | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are `summary` and `sub-org`. Defaults to `summary`. (optional)
	startMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost beginning this month. **Either start_month or start_date should be specified, but not both.** (start_month cannot go beyond two months in the past). Provide an `end_month` to view month-over-month cost. (optional)
	endMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost ending this month. (optional)
	startDate := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to day: `[YYYY-MM-DD]` for cost beginning this day. **Either start_month or start_date should be specified, but not both.** (start_date cannot go beyond two months in the past). Provide an `end_date` to view day-over-day cumulative cost. (optional)
	endDate := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to day: `[YYYY-MM-DD]` for cost ending this day. (optional)
	includeConnectedAccounts := true // bool | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to `false`.  (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetEstimatedCostByOrg(context.Background()).View(view).StartMonth(startMonth).EndMonth(endMonth).StartDate(startDate).EndDate(endDate).IncludeConnectedAccounts(includeConnectedAccounts).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetEstimatedCostByOrg``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEstimatedCostByOrg`: CostByOrgResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetEstimatedCostByOrg`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetEstimatedCostByOrgRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **view** | **string** | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are &#x60;summary&#x60; and &#x60;sub-org&#x60;. Defaults to &#x60;summary&#x60;. | 
 **startMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost beginning this month. **Either start_month or start_date should be specified, but not both.** (start_month cannot go beyond two months in the past). Provide an &#x60;end_month&#x60; to view month-over-month cost. | 
 **endMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost ending this month. | 
 **startDate** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to day: &#x60;[YYYY-MM-DD]&#x60; for cost beginning this day. **Either start_month or start_date should be specified, but not both.** (start_date cannot go beyond two months in the past). Provide an &#x60;end_date&#x60; to view day-over-day cumulative cost. | 
 **endDate** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to day: &#x60;[YYYY-MM-DD]&#x60; for cost ending this day. | 
 **includeConnectedAccounts** | **bool** | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to &#x60;false&#x60;.  | [default to false]

### Return type

[**CostByOrgResponse**](CostByOrgResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHistoricalCostByOrg

> CostByOrgResponse GetHistoricalCostByOrg(ctx).StartMonth(startMonth).View(view).EndMonth(endMonth).IncludeConnectedAccounts(includeConnectedAccounts).Execute()

Get historical cost across your account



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
	startMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost beginning this month.
	view := "view_example" // string | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are `summary` and `sub-org`.  Defaults to `summary`. (optional)
	endMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost ending this month. (optional)
	includeConnectedAccounts := true // bool | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to `false`.  (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetHistoricalCostByOrg(context.Background()).StartMonth(startMonth).View(view).EndMonth(endMonth).IncludeConnectedAccounts(includeConnectedAccounts).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetHistoricalCostByOrg``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHistoricalCostByOrg`: CostByOrgResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetHistoricalCostByOrg`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetHistoricalCostByOrgRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost beginning this month. | 
 **view** | **string** | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are &#x60;summary&#x60; and &#x60;sub-org&#x60;.  Defaults to &#x60;summary&#x60;. | 
 **endMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost ending this month. | 
 **includeConnectedAccounts** | **bool** | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to &#x60;false&#x60;.  | [default to false]

### Return type

[**CostByOrgResponse**](CostByOrgResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetHourlyUsage

> HourlyUsageResponse GetHourlyUsage(ctx).FilterTimestampStart(filterTimestampStart).FilterProductFamilies(filterProductFamilies).FilterTimestampEnd(filterTimestampEnd).FilterIncludeDescendants(filterIncludeDescendants).FilterIncludeConnectedAccounts(filterIncludeConnectedAccounts).FilterIncludeBreakdown(filterIncludeBreakdown).FilterVersions(filterVersions).PageLimit(pageLimit).PageNextRecordId(pageNextRecordId).Execute()

Get hourly usage by product family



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
	filterTimestampStart := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: [YYYY-MM-DDThh] for usage beginning at this hour.
	filterProductFamilies := "filterProductFamilies_example" // string | Comma separated list of product families to retrieve. Available families are `all`, `analyzed_logs`, `application_security`, `audit_trail`, `serverless`, `ci_app`, `cloud_cost_management`, `cloud_siem`, `csm_container_enterprise`, `csm_host_enterprise`, `cspm`, `custom_events`, `cws`, `dbm`, `error_tracking`, `fargate`, `infra_hosts`, `incident_management`, `indexed_logs`, `indexed_spans`, `ingested_spans`, `iot`, `lambda_traced_invocations`, `llm_observability`, `logs`, `network_flows`, `network_hosts`, `network_monitoring`, `observability_pipelines`, `online_archive`, `profiling`, `product_analytics`, `rum`, `rum_browser_sessions`, `rum_mobile_sessions`, `sds`, `snmp`, `software_delivery`, `synthetics_api`, `synthetics_browser`, `synthetics_mobile`, `synthetics_parallel_testing`, `timeseries`, `vuln_management` and `workflow_executions`. The following product family has been **deprecated**: `audit_logs`.
	filterTimestampEnd := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: [YYYY-MM-DDThh] for usage ending **before** this hour. (optional)
	filterIncludeDescendants := true // bool | Include child org usage in the response. Defaults to false. (optional) (default to false)
	filterIncludeConnectedAccounts := true // bool | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to false. (optional) (default to false)
	filterIncludeBreakdown := true // bool | Include breakdown of usage by subcategories where applicable (for product family logs only). Defaults to false. (optional) (default to false)
	filterVersions := "filterVersions_example" // string | Comma separated list of product family versions to use in the format `product_family:version`. For example, `infra_hosts:1.0.0`. If this parameter is not used, the API will use the latest version of each requested product family. Currently all families have one version `1.0.0`. (optional)
	pageLimit := int32(56) // int32 | Maximum number of results to return (between 1 and 500) - defaults to 500 if limit not specified. (optional) (default to 500)
	pageNextRecordId := "pageNextRecordId_example" // string | List following results with a next_record_id provided in the previous query. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetHourlyUsage(context.Background()).FilterTimestampStart(filterTimestampStart).FilterProductFamilies(filterProductFamilies).FilterTimestampEnd(filterTimestampEnd).FilterIncludeDescendants(filterIncludeDescendants).FilterIncludeConnectedAccounts(filterIncludeConnectedAccounts).FilterIncludeBreakdown(filterIncludeBreakdown).FilterVersions(filterVersions).PageLimit(pageLimit).PageNextRecordId(pageNextRecordId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetHourlyUsage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetHourlyUsage`: HourlyUsageResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetHourlyUsage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetHourlyUsageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filterTimestampStart** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: [YYYY-MM-DDThh] for usage beginning at this hour. | 
 **filterProductFamilies** | **string** | Comma separated list of product families to retrieve. Available families are &#x60;all&#x60;, &#x60;analyzed_logs&#x60;, &#x60;application_security&#x60;, &#x60;audit_trail&#x60;, &#x60;serverless&#x60;, &#x60;ci_app&#x60;, &#x60;cloud_cost_management&#x60;, &#x60;cloud_siem&#x60;, &#x60;csm_container_enterprise&#x60;, &#x60;csm_host_enterprise&#x60;, &#x60;cspm&#x60;, &#x60;custom_events&#x60;, &#x60;cws&#x60;, &#x60;dbm&#x60;, &#x60;error_tracking&#x60;, &#x60;fargate&#x60;, &#x60;infra_hosts&#x60;, &#x60;incident_management&#x60;, &#x60;indexed_logs&#x60;, &#x60;indexed_spans&#x60;, &#x60;ingested_spans&#x60;, &#x60;iot&#x60;, &#x60;lambda_traced_invocations&#x60;, &#x60;llm_observability&#x60;, &#x60;logs&#x60;, &#x60;network_flows&#x60;, &#x60;network_hosts&#x60;, &#x60;network_monitoring&#x60;, &#x60;observability_pipelines&#x60;, &#x60;online_archive&#x60;, &#x60;profiling&#x60;, &#x60;product_analytics&#x60;, &#x60;rum&#x60;, &#x60;rum_browser_sessions&#x60;, &#x60;rum_mobile_sessions&#x60;, &#x60;sds&#x60;, &#x60;snmp&#x60;, &#x60;software_delivery&#x60;, &#x60;synthetics_api&#x60;, &#x60;synthetics_browser&#x60;, &#x60;synthetics_mobile&#x60;, &#x60;synthetics_parallel_testing&#x60;, &#x60;timeseries&#x60;, &#x60;vuln_management&#x60; and &#x60;workflow_executions&#x60;. The following product family has been **deprecated**: &#x60;audit_logs&#x60;. | 
 **filterTimestampEnd** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: [YYYY-MM-DDThh] for usage ending **before** this hour. | 
 **filterIncludeDescendants** | **bool** | Include child org usage in the response. Defaults to false. | [default to false]
 **filterIncludeConnectedAccounts** | **bool** | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to false. | [default to false]
 **filterIncludeBreakdown** | **bool** | Include breakdown of usage by subcategories where applicable (for product family logs only). Defaults to false. | [default to false]
 **filterVersions** | **string** | Comma separated list of product family versions to use in the format &#x60;product_family:version&#x60;. For example, &#x60;infra_hosts:1.0.0&#x60;. If this parameter is not used, the API will use the latest version of each requested product family. Currently all families have one version &#x60;1.0.0&#x60;. | 
 **pageLimit** | **int32** | Maximum number of results to return (between 1 and 500) - defaults to 500 if limit not specified. | [default to 500]
 **pageNextRecordId** | **string** | List following results with a next_record_id provided in the previous query. | 

### Return type

[**HourlyUsageResponse**](HourlyUsageResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonthlyCostAttribution

> MonthlyCostAttributionResponse GetMonthlyCostAttribution(ctx).StartMonth(startMonth).Fields(fields).EndMonth(endMonth).SortDirection(sortDirection).SortName(sortName).TagBreakdownKeys(tagBreakdownKeys).NextRecordId(nextRecordId).IncludeDescendants(includeDescendants).Execute()

Get Monthly Cost Attribution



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
	startMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost beginning in this month.
	fields := "fields_example" // string | Comma-separated list specifying cost types (e.g., `<billing_dimension>_on_demand_cost`, `<billing_dimension>_committed_cost`, `<billing_dimension>_total_cost`) and the proportions (`<billing_dimension>_percentage_in_org`, `<billing_dimension>_percentage_in_account`). Use `*` to retrieve all fields. Example: `infra_host_on_demand_cost,infra_host_percentage_in_account` To obtain the complete list of active billing dimensions that can be used to replace `<billing_dimension>` in the field names, make a request to the [Get active billing dimensions API](https://docs.datadoghq.com/api/latest/usage-metering/#get-active-billing-dimensions-for-cost-attribution).
	endMonth := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to month: `[YYYY-MM]` for cost ending this month. (optional)
	sortDirection := openapiclient.SortDirection("desc") // SortDirection | The direction to sort by: `[desc, asc]`. (optional) (default to "desc")
	sortName := "sortName_example" // string | The billing dimension to sort by. Always sorted by total cost. Example: `infra_host`. (optional)
	tagBreakdownKeys := "tagBreakdownKeys_example" // string | Comma separated list of tag keys used to group cost. If no value is provided the cost will not be broken down by tags. To see which tags are available, look for the value of `tag_config_source` in the API response. (optional)
	nextRecordId := "nextRecordId_example" // string | List following results with a next_record_id provided in the previous query. (optional)
	includeDescendants := true // bool | Include child org cost in the response. Defaults to `true`. (optional) (default to true)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetMonthlyCostAttribution(context.Background()).StartMonth(startMonth).Fields(fields).EndMonth(endMonth).SortDirection(sortDirection).SortName(sortName).TagBreakdownKeys(tagBreakdownKeys).NextRecordId(nextRecordId).IncludeDescendants(includeDescendants).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetMonthlyCostAttribution``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonthlyCostAttribution`: MonthlyCostAttributionResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetMonthlyCostAttribution`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetMonthlyCostAttributionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost beginning in this month. | 
 **fields** | **string** | Comma-separated list specifying cost types (e.g., &#x60;&lt;billing_dimension&gt;_on_demand_cost&#x60;, &#x60;&lt;billing_dimension&gt;_committed_cost&#x60;, &#x60;&lt;billing_dimension&gt;_total_cost&#x60;) and the proportions (&#x60;&lt;billing_dimension&gt;_percentage_in_org&#x60;, &#x60;&lt;billing_dimension&gt;_percentage_in_account&#x60;). Use &#x60;*&#x60; to retrieve all fields. Example: &#x60;infra_host_on_demand_cost,infra_host_percentage_in_account&#x60; To obtain the complete list of active billing dimensions that can be used to replace &#x60;&lt;billing_dimension&gt;&#x60; in the field names, make a request to the [Get active billing dimensions API](https://docs.datadoghq.com/api/latest/usage-metering/#get-active-billing-dimensions-for-cost-attribution). | 
 **endMonth** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to month: &#x60;[YYYY-MM]&#x60; for cost ending this month. | 
 **sortDirection** | [**SortDirection**](SortDirection.md) | The direction to sort by: &#x60;[desc, asc]&#x60;. | [default to &quot;desc&quot;]
 **sortName** | **string** | The billing dimension to sort by. Always sorted by total cost. Example: &#x60;infra_host&#x60;. | 
 **tagBreakdownKeys** | **string** | Comma separated list of tag keys used to group cost. If no value is provided the cost will not be broken down by tags. To see which tags are available, look for the value of &#x60;tag_config_source&#x60; in the API response. | 
 **nextRecordId** | **string** | List following results with a next_record_id provided in the previous query. | 
 **includeDescendants** | **bool** | Include child org cost in the response. Defaults to &#x60;true&#x60;. | [default to true]

### Return type

[**MonthlyCostAttributionResponse**](MonthlyCostAttributionResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetProjectedCost

> ProjectedCostResponse GetProjectedCost(ctx).View(view).IncludeConnectedAccounts(includeConnectedAccounts).Execute()

Get projected cost across your account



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
	view := "view_example" // string | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are `summary` and `sub-org`. Defaults to `summary`. (optional)
	includeConnectedAccounts := true // bool | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to `false`.  (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetProjectedCost(context.Background()).View(view).IncludeConnectedAccounts(includeConnectedAccounts).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetProjectedCost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetProjectedCost`: ProjectedCostResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetProjectedCost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetProjectedCostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **view** | **string** | String to specify whether cost is broken down at a parent-org level or at the sub-org level. Available views are &#x60;summary&#x60; and &#x60;sub-org&#x60;. Defaults to &#x60;summary&#x60;. | 
 **includeConnectedAccounts** | **bool** | Boolean to specify whether to include accounts connected to the current account as partner customers in the Datadog partner network program. Defaults to &#x60;false&#x60;.  | [default to false]

### Return type

[**ProjectedCostResponse**](ProjectedCostResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUsageApplicationSecurityMonitoring

> UsageApplicationSecurityMonitoringResponse GetUsageApplicationSecurityMonitoring(ctx).StartHr(startHr).EndHr(endHr).Execute()

Get hourly usage for application security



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
	startHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage beginning at this hour.
	endHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage ending **before** this hour. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetUsageApplicationSecurityMonitoring(context.Background()).StartHr(startHr).EndHr(endHr).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetUsageApplicationSecurityMonitoring``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUsageApplicationSecurityMonitoring`: UsageApplicationSecurityMonitoringResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetUsageApplicationSecurityMonitoring`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetUsageApplicationSecurityMonitoringRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage beginning at this hour. | 
 **endHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage ending **before** this hour. | 

### Return type

[**UsageApplicationSecurityMonitoringResponse**](UsageApplicationSecurityMonitoringResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUsageLambdaTracedInvocations

> UsageLambdaTracedInvocationsResponse GetUsageLambdaTracedInvocations(ctx).StartHr(startHr).EndHr(endHr).Execute()

Get hourly usage for Lambda traced invocations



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
	startHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage beginning at this hour.
	endHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage ending **before** this hour. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetUsageLambdaTracedInvocations(context.Background()).StartHr(startHr).EndHr(endHr).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetUsageLambdaTracedInvocations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUsageLambdaTracedInvocations`: UsageLambdaTracedInvocationsResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetUsageLambdaTracedInvocations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetUsageLambdaTracedInvocationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage beginning at this hour. | 
 **endHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage ending **before** this hour. | 

### Return type

[**UsageLambdaTracedInvocationsResponse**](UsageLambdaTracedInvocationsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUsageObservabilityPipelines

> UsageObservabilityPipelinesResponse GetUsageObservabilityPipelines(ctx).StartHr(startHr).EndHr(endHr).Execute()

Get hourly usage for observability pipelines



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
	startHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage beginning at this hour.
	endHr := time.Now() // time.Time | Datetime in ISO-8601 format, UTC, precise to hour: `[YYYY-MM-DDThh]` for usage ending **before** this hour. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.UsageMeteringAPI.GetUsageObservabilityPipelines(context.Background()).StartHr(startHr).EndHr(endHr).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `UsageMeteringAPI.GetUsageObservabilityPipelines``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUsageObservabilityPipelines`: UsageObservabilityPipelinesResponse
	fmt.Fprintf(os.Stdout, "Response from `UsageMeteringAPI.GetUsageObservabilityPipelines`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetUsageObservabilityPipelinesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage beginning at this hour. | 
 **endHr** | **time.Time** | Datetime in ISO-8601 format, UTC, precise to hour: &#x60;[YYYY-MM-DDThh]&#x60; for usage ending **before** this hour. | 

### Return type

[**UsageObservabilityPipelinesResponse**](UsageObservabilityPipelinesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json;datetime-format=rfc3339

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

