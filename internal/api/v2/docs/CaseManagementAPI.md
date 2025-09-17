# \CaseManagementAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ArchiveCase**](CaseManagementAPI.md#ArchiveCase) | **Post** /api/v2/cases/{case_id}/archive | Archive case
[**AssignCase**](CaseManagementAPI.md#AssignCase) | **Post** /api/v2/cases/{case_id}/assign | Assign case
[**CreateCase**](CaseManagementAPI.md#CreateCase) | **Post** /api/v2/cases | Create a case
[**CreateProject**](CaseManagementAPI.md#CreateProject) | **Post** /api/v2/cases/projects | Create a project
[**DeleteProject**](CaseManagementAPI.md#DeleteProject) | **Delete** /api/v2/cases/projects/{project_id} | Remove a project
[**GetCase**](CaseManagementAPI.md#GetCase) | **Get** /api/v2/cases/{case_id} | Get the details of a case
[**GetProject**](CaseManagementAPI.md#GetProject) | **Get** /api/v2/cases/projects/{project_id} | Get the details of a project
[**GetProjects**](CaseManagementAPI.md#GetProjects) | **Get** /api/v2/cases/projects | Get all projects
[**SearchCases**](CaseManagementAPI.md#SearchCases) | **Get** /api/v2/cases | Search cases
[**UnarchiveCase**](CaseManagementAPI.md#UnarchiveCase) | **Post** /api/v2/cases/{case_id}/unarchive | Unarchive case
[**UnassignCase**](CaseManagementAPI.md#UnassignCase) | **Post** /api/v2/cases/{case_id}/unassign | Unassign case
[**UpdateAttributes**](CaseManagementAPI.md#UpdateAttributes) | **Post** /api/v2/cases/{case_id}/attributes | Update case attributes
[**UpdatePriority**](CaseManagementAPI.md#UpdatePriority) | **Post** /api/v2/cases/{case_id}/priority | Update case priority
[**UpdateStatus**](CaseManagementAPI.md#UpdateStatus) | **Post** /api/v2/cases/{case_id}/status | Update case status



## ArchiveCase

> CaseResponse ArchiveCase(ctx, caseId).CaseEmptyRequest(caseEmptyRequest).Execute()

Archive case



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseEmptyRequest := *openapiclient.NewCaseEmptyRequest(*openapiclient.NewCaseEmpty(openapiclient.CaseResourceType("case"))) // CaseEmptyRequest | Archive case payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.ArchiveCase(context.Background(), caseId).CaseEmptyRequest(caseEmptyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.ArchiveCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ArchiveCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.ArchiveCase`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiArchiveCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseEmptyRequest** | [**CaseEmptyRequest**](CaseEmptyRequest.md) | Archive case payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AssignCase

> CaseResponse AssignCase(ctx, caseId).CaseAssignRequest(caseAssignRequest).Execute()

Assign case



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseAssignRequest := *openapiclient.NewCaseAssignRequest(*openapiclient.NewCaseAssign(*openapiclient.NewCaseAssignAttributes("f98a5a5b-e0ff-45d4-b2f5-afe6e74de504"), openapiclient.CaseResourceType("case"))) // CaseAssignRequest | Assign case payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.AssignCase(context.Background(), caseId).CaseAssignRequest(caseAssignRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.AssignCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AssignCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.AssignCase`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiAssignCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseAssignRequest** | [**CaseAssignRequest**](CaseAssignRequest.md) | Assign case payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCase

> CaseResponse CreateCase(ctx).CaseCreateRequest(caseCreateRequest).Execute()

Create a case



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
	caseCreateRequest := *openapiclient.NewCaseCreateRequest(*openapiclient.NewCaseCreate(*openapiclient.NewCaseCreateAttributes("Security breach investigation", openapiclient.CaseType("STANDARD")), openapiclient.CaseResourceType("case"))) // CaseCreateRequest | Case payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.CreateCase(context.Background()).CaseCreateRequest(caseCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.CreateCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.CreateCase`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **caseCreateRequest** | [**CaseCreateRequest**](CaseCreateRequest.md) | Case payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateProject

> ProjectResponse CreateProject(ctx).ProjectCreateRequest(projectCreateRequest).Execute()

Create a project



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
	projectCreateRequest := *openapiclient.NewProjectCreateRequest(*openapiclient.NewProjectCreate(*openapiclient.NewProjectCreateAttributes("SEC", "Security Investigation"), openapiclient.ProjectResourceType("project"))) // ProjectCreateRequest | Project payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.CreateProject(context.Background()).ProjectCreateRequest(projectCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.CreateProject``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateProject`: ProjectResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.CreateProject`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateProjectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **projectCreateRequest** | [**ProjectCreateRequest**](ProjectCreateRequest.md) | Project payload | 

### Return type

[**ProjectResponse**](ProjectResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteProject

> DeleteProject(ctx, projectId).Execute()

Remove a project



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
	projectId := "e555e290-ed65-49bd-ae18-8acbfcf18db7" // string | Project UUID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.CaseManagementAPI.DeleteProject(context.Background(), projectId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.DeleteProject``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**projectId** | **string** | Project UUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteProjectRequest struct via the builder pattern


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


## GetCase

> CaseResponse GetCase(ctx, caseId).Execute()

Get the details of a case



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.GetCase(context.Background(), caseId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.GetCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.GetCase`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetProject

> ProjectResponse GetProject(ctx, projectId).Execute()

Get the details of a project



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
	projectId := "e555e290-ed65-49bd-ae18-8acbfcf18db7" // string | Project UUID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.GetProject(context.Background(), projectId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.GetProject``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetProject`: ProjectResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.GetProject`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**projectId** | **string** | Project UUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetProjectRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ProjectResponse**](ProjectResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetProjects

> ProjectsResponse GetProjects(ctx).Execute()

Get all projects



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
	resp, r, err := apiClient.CaseManagementAPI.GetProjects(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.GetProjects``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetProjects`: ProjectsResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.GetProjects`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetProjectsRequest struct via the builder pattern


### Return type

[**ProjectsResponse**](ProjectsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchCases

> CasesResponse SearchCases(ctx).PageSize(pageSize).PageNumber(pageNumber).SortField(sortField).Filter(filter).SortAsc(sortAsc).Execute()

Search cases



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
	sortField := openapiclient.CaseSortableField("created_at") // CaseSortableField | Specify which field to sort (optional)
	filter := "status:open (team:case-management OR team:event-management)" // string | Search query (optional)
	sortAsc := true // bool | Specify if order is ascending or not (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.SearchCases(context.Background()).PageSize(pageSize).PageNumber(pageNumber).SortField(sortField).Filter(filter).SortAsc(sortAsc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.SearchCases``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchCases`: CasesResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.SearchCases`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchCasesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sortField** | [**CaseSortableField**](CaseSortableField.md) | Specify which field to sort | 
 **filter** | **string** | Search query | 
 **sortAsc** | **bool** | Specify if order is ascending or not | [default to false]

### Return type

[**CasesResponse**](CasesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnarchiveCase

> CaseResponse UnarchiveCase(ctx, caseId).CaseEmptyRequest(caseEmptyRequest).Execute()

Unarchive case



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseEmptyRequest := *openapiclient.NewCaseEmptyRequest(*openapiclient.NewCaseEmpty(openapiclient.CaseResourceType("case"))) // CaseEmptyRequest | Unarchive case payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.UnarchiveCase(context.Background(), caseId).CaseEmptyRequest(caseEmptyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.UnarchiveCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnarchiveCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.UnarchiveCase`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnarchiveCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseEmptyRequest** | [**CaseEmptyRequest**](CaseEmptyRequest.md) | Unarchive case payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnassignCase

> CaseResponse UnassignCase(ctx, caseId).CaseEmptyRequest(caseEmptyRequest).Execute()

Unassign case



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseEmptyRequest := *openapiclient.NewCaseEmptyRequest(*openapiclient.NewCaseEmpty(openapiclient.CaseResourceType("case"))) // CaseEmptyRequest | Unassign case payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.UnassignCase(context.Background(), caseId).CaseEmptyRequest(caseEmptyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.UnassignCase``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnassignCase`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.UnassignCase`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnassignCaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseEmptyRequest** | [**CaseEmptyRequest**](CaseEmptyRequest.md) | Unassign case payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAttributes

> CaseResponse UpdateAttributes(ctx, caseId).CaseUpdateAttributesRequest(caseUpdateAttributesRequest).Execute()

Update case attributes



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseUpdateAttributesRequest := *openapiclient.NewCaseUpdateAttributesRequest(*openapiclient.NewCaseUpdateAttributes(*openapiclient.NewCaseUpdateAttributesAttributes(map[string][]string{"key": []string{"Inner_example"}}), openapiclient.CaseResourceType("case"))) // CaseUpdateAttributesRequest | Case attributes update payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.UpdateAttributes(context.Background(), caseId).CaseUpdateAttributesRequest(caseUpdateAttributesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.UpdateAttributes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAttributes`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.UpdateAttributes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAttributesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseUpdateAttributesRequest** | [**CaseUpdateAttributesRequest**](CaseUpdateAttributesRequest.md) | Case attributes update payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdatePriority

> CaseResponse UpdatePriority(ctx, caseId).CaseUpdatePriorityRequest(caseUpdatePriorityRequest).Execute()

Update case priority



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseUpdatePriorityRequest := *openapiclient.NewCaseUpdatePriorityRequest(*openapiclient.NewCaseUpdatePriority(*openapiclient.NewCaseUpdatePriorityAttributes(openapiclient.CasePriority("NOT_DEFINED")), openapiclient.CaseResourceType("case"))) // CaseUpdatePriorityRequest | Case priority update payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.UpdatePriority(context.Background(), caseId).CaseUpdatePriorityRequest(caseUpdatePriorityRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.UpdatePriority``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdatePriority`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.UpdatePriority`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdatePriorityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseUpdatePriorityRequest** | [**CaseUpdatePriorityRequest**](CaseUpdatePriorityRequest.md) | Case priority update payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateStatus

> CaseResponse UpdateStatus(ctx, caseId).CaseUpdateStatusRequest(caseUpdateStatusRequest).Execute()

Update case status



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
	caseId := "f98a5a5b-e0ff-45d4-b2f5-afe6e74de504" // string | Case's UUID or key
	caseUpdateStatusRequest := *openapiclient.NewCaseUpdateStatusRequest(*openapiclient.NewCaseUpdateStatus(*openapiclient.NewCaseUpdateStatusAttributes(openapiclient.CaseStatus("OPEN")), openapiclient.CaseResourceType("case"))) // CaseUpdateStatusRequest | Case status update payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CaseManagementAPI.UpdateStatus(context.Background(), caseId).CaseUpdateStatusRequest(caseUpdateStatusRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CaseManagementAPI.UpdateStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateStatus`: CaseResponse
	fmt.Fprintf(os.Stdout, "Response from `CaseManagementAPI.UpdateStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**caseId** | **string** | Case&#39;s UUID or key | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **caseUpdateStatusRequest** | [**CaseUpdateStatusRequest**](CaseUpdateStatusRequest.md) | Case status update payload | 

### Return type

[**CaseResponse**](CaseResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

