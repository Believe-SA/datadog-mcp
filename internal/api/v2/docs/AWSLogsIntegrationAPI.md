# \AWSLogsIntegrationAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListAWSLogsServices**](AWSLogsIntegrationAPI.md#ListAWSLogsServices) | **Get** /api/v2/integration/aws/logs/services | Get list of AWS log ready services



## ListAWSLogsServices

> AWSLogsServicesResponse ListAWSLogsServices(ctx).Execute()

Get list of AWS log ready services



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
	resp, r, err := apiClient.AWSLogsIntegrationAPI.ListAWSLogsServices(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSLogsIntegrationAPI.ListAWSLogsServices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAWSLogsServices`: AWSLogsServicesResponse
	fmt.Fprintf(os.Stdout, "Response from `AWSLogsIntegrationAPI.ListAWSLogsServices`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListAWSLogsServicesRequest struct via the builder pattern


### Return type

[**AWSLogsServicesResponse**](AWSLogsServicesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

