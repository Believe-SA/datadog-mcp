# \ErrorTrackingAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetIssue**](ErrorTrackingAPI.md#GetIssue) | **Get** /api/v2/error-tracking/issues/{issue_id} | Get the details of an error tracking issue
[**SearchIssues**](ErrorTrackingAPI.md#SearchIssues) | **Post** /api/v2/error-tracking/issues/search | Search error tracking issues
[**UpdateIssueAssignee**](ErrorTrackingAPI.md#UpdateIssueAssignee) | **Put** /api/v2/error-tracking/issues/{issue_id}/assignee | Update the assignee of an issue
[**UpdateIssueState**](ErrorTrackingAPI.md#UpdateIssueState) | **Put** /api/v2/error-tracking/issues/{issue_id}/state | Update the state of an issue



## GetIssue

> IssueResponse GetIssue(ctx, issueId).Include(include).Execute()

Get the details of an error tracking issue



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
	issueId := "c1726a66-1f64-11ee-b338-da7ad0900002" // string | The identifier of the issue.
	include := []openapiclient.GetIssueIncludeQueryParameterItem{openapiclient.GetIssueIncludeQueryParameterItem("assignee")} // []GetIssueIncludeQueryParameterItem | Comma-separated list of relationship objects that should be included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ErrorTrackingAPI.GetIssue(context.Background(), issueId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ErrorTrackingAPI.GetIssue``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIssue`: IssueResponse
	fmt.Fprintf(os.Stdout, "Response from `ErrorTrackingAPI.GetIssue`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**issueId** | **string** | The identifier of the issue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIssueRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | [**[]GetIssueIncludeQueryParameterItem**](GetIssueIncludeQueryParameterItem.md) | Comma-separated list of relationship objects that should be included in the response. | 

### Return type

[**IssueResponse**](IssueResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchIssues

> IssuesSearchResponse SearchIssues(ctx).IssuesSearchRequest(issuesSearchRequest).Include(include).Execute()

Search error tracking issues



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
	issuesSearchRequest := *openapiclient.NewIssuesSearchRequest(*openapiclient.NewIssuesSearchRequestData(*openapiclient.NewIssuesSearchRequestDataAttributes(int64(1671612804000), "service:orders-* AND @language:go", int64(1671620004000)), openapiclient.IssuesSearchRequestDataType("search_request"))) // IssuesSearchRequest | Search issues request payload.
	include := []openapiclient.SearchIssuesIncludeQueryParameterItem{openapiclient.SearchIssuesIncludeQueryParameterItem("issue")} // []SearchIssuesIncludeQueryParameterItem | Comma-separated list of relationship objects that should be included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ErrorTrackingAPI.SearchIssues(context.Background()).IssuesSearchRequest(issuesSearchRequest).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ErrorTrackingAPI.SearchIssues``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchIssues`: IssuesSearchResponse
	fmt.Fprintf(os.Stdout, "Response from `ErrorTrackingAPI.SearchIssues`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchIssuesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **issuesSearchRequest** | [**IssuesSearchRequest**](IssuesSearchRequest.md) | Search issues request payload. | 
 **include** | [**[]SearchIssuesIncludeQueryParameterItem**](SearchIssuesIncludeQueryParameterItem.md) | Comma-separated list of relationship objects that should be included in the response. | 

### Return type

[**IssuesSearchResponse**](IssuesSearchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIssueAssignee

> IssueResponse UpdateIssueAssignee(ctx, issueId).IssueUpdateAssigneeRequest(issueUpdateAssigneeRequest).Execute()

Update the assignee of an issue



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
	issueId := "c1726a66-1f64-11ee-b338-da7ad0900002" // string | The identifier of the issue.
	issueUpdateAssigneeRequest := *openapiclient.NewIssueUpdateAssigneeRequest(*openapiclient.NewIssueUpdateAssigneeRequestData("87cb11a0-278c-440a-99fe-701223c80296", openapiclient.IssueUpdateAssigneeRequestDataType("assignee"))) // IssueUpdateAssigneeRequest | Update issue assignee request payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ErrorTrackingAPI.UpdateIssueAssignee(context.Background(), issueId).IssueUpdateAssigneeRequest(issueUpdateAssigneeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ErrorTrackingAPI.UpdateIssueAssignee``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIssueAssignee`: IssueResponse
	fmt.Fprintf(os.Stdout, "Response from `ErrorTrackingAPI.UpdateIssueAssignee`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**issueId** | **string** | The identifier of the issue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIssueAssigneeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **issueUpdateAssigneeRequest** | [**IssueUpdateAssigneeRequest**](IssueUpdateAssigneeRequest.md) | Update issue assignee request payload. | 

### Return type

[**IssueResponse**](IssueResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIssueState

> IssueResponse UpdateIssueState(ctx, issueId).IssueUpdateStateRequest(issueUpdateStateRequest).Execute()

Update the state of an issue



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
	issueId := "c1726a66-1f64-11ee-b338-da7ad0900002" // string | The identifier of the issue.
	issueUpdateStateRequest := *openapiclient.NewIssueUpdateStateRequest(*openapiclient.NewIssueUpdateStateRequestData(*openapiclient.NewIssueUpdateStateRequestDataAttributes(openapiclient.IssueState("OPEN")), "c1726a66-1f64-11ee-b338-da7ad0900002", openapiclient.IssueUpdateStateRequestDataType("error_tracking_issue"))) // IssueUpdateStateRequest | Update issue state request payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ErrorTrackingAPI.UpdateIssueState(context.Background(), issueId).IssueUpdateStateRequest(issueUpdateStateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ErrorTrackingAPI.UpdateIssueState``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIssueState`: IssueResponse
	fmt.Fprintf(os.Stdout, "Response from `ErrorTrackingAPI.UpdateIssueState`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**issueId** | **string** | The identifier of the issue. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIssueStateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **issueUpdateStateRequest** | [**IssueUpdateStateRequest**](IssueUpdateStateRequest.md) | Update issue state request payload. | 

### Return type

[**IssueResponse**](IssueResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

