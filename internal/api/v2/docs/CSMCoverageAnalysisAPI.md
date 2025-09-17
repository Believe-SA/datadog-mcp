# \CSMCoverageAnalysisAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetCSMCloudAccountsCoverageAnalysis**](CSMCoverageAnalysisAPI.md#GetCSMCloudAccountsCoverageAnalysis) | **Get** /api/v2/csm/onboarding/coverage_analysis/cloud_accounts | Get the CSM Cloud Accounts Coverage Analysis
[**GetCSMHostsAndContainersCoverageAnalysis**](CSMCoverageAnalysisAPI.md#GetCSMHostsAndContainersCoverageAnalysis) | **Get** /api/v2/csm/onboarding/coverage_analysis/hosts_and_containers | Get the CSM Hosts and Containers Coverage Analysis
[**GetCSMServerlessCoverageAnalysis**](CSMCoverageAnalysisAPI.md#GetCSMServerlessCoverageAnalysis) | **Get** /api/v2/csm/onboarding/coverage_analysis/serverless | Get the CSM Serverless Coverage Analysis



## GetCSMCloudAccountsCoverageAnalysis

> CsmCloudAccountsCoverageAnalysisResponse GetCSMCloudAccountsCoverageAnalysis(ctx).Execute()

Get the CSM Cloud Accounts Coverage Analysis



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
	resp, r, err := apiClient.CSMCoverageAnalysisAPI.GetCSMCloudAccountsCoverageAnalysis(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMCoverageAnalysisAPI.GetCSMCloudAccountsCoverageAnalysis``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCSMCloudAccountsCoverageAnalysis`: CsmCloudAccountsCoverageAnalysisResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMCoverageAnalysisAPI.GetCSMCloudAccountsCoverageAnalysis`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetCSMCloudAccountsCoverageAnalysisRequest struct via the builder pattern


### Return type

[**CsmCloudAccountsCoverageAnalysisResponse**](CsmCloudAccountsCoverageAnalysisResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCSMHostsAndContainersCoverageAnalysis

> CsmHostsAndContainersCoverageAnalysisResponse GetCSMHostsAndContainersCoverageAnalysis(ctx).Execute()

Get the CSM Hosts and Containers Coverage Analysis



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
	resp, r, err := apiClient.CSMCoverageAnalysisAPI.GetCSMHostsAndContainersCoverageAnalysis(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMCoverageAnalysisAPI.GetCSMHostsAndContainersCoverageAnalysis``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCSMHostsAndContainersCoverageAnalysis`: CsmHostsAndContainersCoverageAnalysisResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMCoverageAnalysisAPI.GetCSMHostsAndContainersCoverageAnalysis`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetCSMHostsAndContainersCoverageAnalysisRequest struct via the builder pattern


### Return type

[**CsmHostsAndContainersCoverageAnalysisResponse**](CsmHostsAndContainersCoverageAnalysisResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCSMServerlessCoverageAnalysis

> CsmServerlessCoverageAnalysisResponse GetCSMServerlessCoverageAnalysis(ctx).Execute()

Get the CSM Serverless Coverage Analysis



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
	resp, r, err := apiClient.CSMCoverageAnalysisAPI.GetCSMServerlessCoverageAnalysis(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CSMCoverageAnalysisAPI.GetCSMServerlessCoverageAnalysis``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCSMServerlessCoverageAnalysis`: CsmServerlessCoverageAnalysisResponse
	fmt.Fprintf(os.Stdout, "Response from `CSMCoverageAnalysisAPI.GetCSMServerlessCoverageAnalysis`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetCSMServerlessCoverageAnalysisRequest struct via the builder pattern


### Return type

[**CsmServerlessCoverageAnalysisResponse**](CsmServerlessCoverageAnalysisResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

