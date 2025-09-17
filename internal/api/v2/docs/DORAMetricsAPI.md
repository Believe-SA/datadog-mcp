# \DORAMetricsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateDORADeployment**](DORAMetricsAPI.md#CreateDORADeployment) | **Post** /api/v2/dora/deployment | Send a deployment event for DORA Metrics
[**CreateDORAFailure**](DORAMetricsAPI.md#CreateDORAFailure) | **Post** /api/v2/dora/failure | Send a failure event for DORA Metrics
[**CreateDORAIncident**](DORAMetricsAPI.md#CreateDORAIncident) | **Post** /api/v2/dora/incident | Send an incident event for DORA Metrics
[**GetDORADeployment**](DORAMetricsAPI.md#GetDORADeployment) | **Get** /api/v2/dora/deployments/{deployment_id} | Get a deployment event
[**GetDORAFailure**](DORAMetricsAPI.md#GetDORAFailure) | **Get** /api/v2/dora/failures/{failure_id} | Get a failure event
[**ListDORADeployments**](DORAMetricsAPI.md#ListDORADeployments) | **Post** /api/v2/dora/deployments | Get a list of deployment events
[**ListDORAFailures**](DORAMetricsAPI.md#ListDORAFailures) | **Post** /api/v2/dora/failures | Get a list of failure events



## CreateDORADeployment

> DORADeploymentResponse CreateDORADeployment(ctx).Body(body).Execute()

Send a deployment event for DORA Metrics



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
	body := *openapiclient.NewDORADeploymentRequest(*openapiclient.NewDORADeploymentRequestData(*openapiclient.NewDORADeploymentRequestAttributes(int64(1693491984000000000), "shopist", int64(1693491974000000000)))) // DORADeploymentRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.CreateDORADeployment(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.CreateDORADeployment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDORADeployment`: DORADeploymentResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.CreateDORADeployment`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDORADeploymentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DORADeploymentRequest**](DORADeploymentRequest.md) |  | 

### Return type

[**DORADeploymentResponse**](DORADeploymentResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDORAFailure

> DORAFailureResponse CreateDORAFailure(ctx).Body(body).Execute()

Send a failure event for DORA Metrics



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
	body := *openapiclient.NewDORAFailureRequest(*openapiclient.NewDORAFailureRequestData(*openapiclient.NewDORAFailureRequestAttributes(int64(1693491974000000000)))) // DORAFailureRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.CreateDORAFailure(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.CreateDORAFailure``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDORAFailure`: DORAFailureResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.CreateDORAFailure`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDORAFailureRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DORAFailureRequest**](DORAFailureRequest.md) |  | 

### Return type

[**DORAFailureResponse**](DORAFailureResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDORAIncident

> DORAFailureResponse CreateDORAIncident(ctx).Body(body).Execute()

Send an incident event for DORA Metrics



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
	body := *openapiclient.NewDORAFailureRequest(*openapiclient.NewDORAFailureRequestData(*openapiclient.NewDORAFailureRequestAttributes(int64(1693491974000000000)))) // DORAFailureRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.CreateDORAIncident(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.CreateDORAIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDORAIncident`: DORAFailureResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.CreateDORAIncident`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDORAIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DORAFailureRequest**](DORAFailureRequest.md) |  | 

### Return type

[**DORAFailureResponse**](DORAFailureResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDORADeployment

> DORAFetchResponse GetDORADeployment(ctx, deploymentId).Execute()

Get a deployment event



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
	deploymentId := "deploymentId_example" // string | The ID of the deployment event.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.GetDORADeployment(context.Background(), deploymentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.GetDORADeployment``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDORADeployment`: DORAFetchResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.GetDORADeployment`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deploymentId** | **string** | The ID of the deployment event. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDORADeploymentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DORAFetchResponse**](DORAFetchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDORAFailure

> DORAFetchResponse GetDORAFailure(ctx, failureId).Execute()

Get a failure event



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
	failureId := "failureId_example" // string | The ID of the failure event.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.GetDORAFailure(context.Background(), failureId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.GetDORAFailure``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDORAFailure`: DORAFetchResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.GetDORAFailure`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**failureId** | **string** | The ID of the failure event. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDORAFailureRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DORAFetchResponse**](DORAFetchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDORADeployments

> DORAListResponse ListDORADeployments(ctx).Body(body).Execute()

Get a list of deployment events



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
	body := *openapiclient.NewDORAListDeploymentsRequest(*openapiclient.NewDORAListDeploymentsRequestData(*openapiclient.NewDORAListDeploymentsRequestAttributes())) // DORAListDeploymentsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.ListDORADeployments(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.ListDORADeployments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDORADeployments`: DORAListResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.ListDORADeployments`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDORADeploymentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DORAListDeploymentsRequest**](DORAListDeploymentsRequest.md) |  | 

### Return type

[**DORAListResponse**](DORAListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDORAFailures

> DORAListResponse ListDORAFailures(ctx).Body(body).Execute()

Get a list of failure events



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
	body := *openapiclient.NewDORAListFailuresRequest(*openapiclient.NewDORAListFailuresRequestData(*openapiclient.NewDORAListFailuresRequestAttributes())) // DORAListFailuresRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DORAMetricsAPI.ListDORAFailures(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DORAMetricsAPI.ListDORAFailures``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDORAFailures`: DORAListResponse
	fmt.Fprintf(os.Stdout, "Response from `DORAMetricsAPI.ListDORAFailures`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDORAFailuresRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DORAListFailuresRequest**](DORAListFailuresRequest.md) |  | 

### Return type

[**DORAListResponse**](DORAListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

