# \ServiceLevelObjectivesAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateSLOReportJob**](ServiceLevelObjectivesAPI.md#CreateSLOReportJob) | **Post** /api/v2/slo/report | Create a new SLO report
[**GetSLOReport**](ServiceLevelObjectivesAPI.md#GetSLOReport) | **Get** /api/v2/slo/report/{report_id}/download | Get SLO report
[**GetSLOReportJobStatus**](ServiceLevelObjectivesAPI.md#GetSLOReportJobStatus) | **Get** /api/v2/slo/report/{report_id}/status | Get SLO report status



## CreateSLOReportJob

> SLOReportPostResponse CreateSLOReportJob(ctx).Body(body).Execute()

Create a new SLO report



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
	body := *openapiclient.NewSloReportCreateRequest(*openapiclient.NewSloReportCreateRequestData(*openapiclient.NewSloReportCreateRequestAttributes(int64(1690901870), "slo_type:metric", int64(1706803070)))) // SloReportCreateRequest | Create SLO report job request body.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceLevelObjectivesAPI.CreateSLOReportJob(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceLevelObjectivesAPI.CreateSLOReportJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSLOReportJob`: SLOReportPostResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceLevelObjectivesAPI.CreateSLOReportJob`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSLOReportJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SloReportCreateRequest**](SloReportCreateRequest.md) | Create SLO report job request body. | 

### Return type

[**SLOReportPostResponse**](SLOReportPostResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSLOReport

> string GetSLOReport(ctx, reportId).Execute()

Get SLO report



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
	reportId := "reportId_example" // string | The ID of the report job.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceLevelObjectivesAPI.GetSLOReport(context.Background(), reportId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceLevelObjectivesAPI.GetSLOReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSLOReport`: string
	fmt.Fprintf(os.Stdout, "Response from `ServiceLevelObjectivesAPI.GetSLOReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**reportId** | **string** | The ID of the report job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSLOReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**string**

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/csv, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSLOReportJobStatus

> SLOReportStatusGetResponse GetSLOReportJobStatus(ctx, reportId).Execute()

Get SLO report status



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
	reportId := "reportId_example" // string | The ID of the report job.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ServiceLevelObjectivesAPI.GetSLOReportJobStatus(context.Background(), reportId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ServiceLevelObjectivesAPI.GetSLOReportJobStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSLOReportJobStatus`: SLOReportStatusGetResponse
	fmt.Fprintf(os.Stdout, "Response from `ServiceLevelObjectivesAPI.GetSLOReportJobStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**reportId** | **string** | The ID of the report job. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSLOReportJobStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SLOReportStatusGetResponse**](SLOReportStatusGetResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

