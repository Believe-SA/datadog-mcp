# \IncidentsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateIncident**](IncidentsAPI.md#CreateIncident) | **Post** /api/v2/incidents | Create an incident
[**CreateIncidentIntegration**](IncidentsAPI.md#CreateIncidentIntegration) | **Post** /api/v2/incidents/{incident_id}/relationships/integrations | Create an incident integration metadata
[**CreateIncidentTodo**](IncidentsAPI.md#CreateIncidentTodo) | **Post** /api/v2/incidents/{incident_id}/relationships/todos | Create an incident todo
[**CreateIncidentType**](IncidentsAPI.md#CreateIncidentType) | **Post** /api/v2/incidents/config/types | Create an incident type
[**DeleteIncident**](IncidentsAPI.md#DeleteIncident) | **Delete** /api/v2/incidents/{incident_id} | Delete an existing incident
[**DeleteIncidentIntegration**](IncidentsAPI.md#DeleteIncidentIntegration) | **Delete** /api/v2/incidents/{incident_id}/relationships/integrations/{integration_metadata_id} | Delete an incident integration metadata
[**DeleteIncidentTodo**](IncidentsAPI.md#DeleteIncidentTodo) | **Delete** /api/v2/incidents/{incident_id}/relationships/todos/{todo_id} | Delete an incident todo
[**DeleteIncidentType**](IncidentsAPI.md#DeleteIncidentType) | **Delete** /api/v2/incidents/config/types/{incident_type_id} | Delete an incident type
[**GetIncident**](IncidentsAPI.md#GetIncident) | **Get** /api/v2/incidents/{incident_id} | Get the details of an incident
[**GetIncidentIntegration**](IncidentsAPI.md#GetIncidentIntegration) | **Get** /api/v2/incidents/{incident_id}/relationships/integrations/{integration_metadata_id} | Get incident integration metadata details
[**GetIncidentTodo**](IncidentsAPI.md#GetIncidentTodo) | **Get** /api/v2/incidents/{incident_id}/relationships/todos/{todo_id} | Get incident todo details
[**GetIncidentType**](IncidentsAPI.md#GetIncidentType) | **Get** /api/v2/incidents/config/types/{incident_type_id} | Get incident type details
[**ListIncidentAttachments**](IncidentsAPI.md#ListIncidentAttachments) | **Get** /api/v2/incidents/{incident_id}/attachments | Get a list of attachments
[**ListIncidentIntegrations**](IncidentsAPI.md#ListIncidentIntegrations) | **Get** /api/v2/incidents/{incident_id}/relationships/integrations | Get a list of an incident&#39;s integration metadata
[**ListIncidentTodos**](IncidentsAPI.md#ListIncidentTodos) | **Get** /api/v2/incidents/{incident_id}/relationships/todos | Get a list of an incident&#39;s todos
[**ListIncidentTypes**](IncidentsAPI.md#ListIncidentTypes) | **Get** /api/v2/incidents/config/types | Get a list of incident types
[**ListIncidents**](IncidentsAPI.md#ListIncidents) | **Get** /api/v2/incidents | Get a list of incidents
[**SearchIncidents**](IncidentsAPI.md#SearchIncidents) | **Get** /api/v2/incidents/search | Search for incidents
[**UpdateIncident**](IncidentsAPI.md#UpdateIncident) | **Patch** /api/v2/incidents/{incident_id} | Update an existing incident
[**UpdateIncidentAttachments**](IncidentsAPI.md#UpdateIncidentAttachments) | **Patch** /api/v2/incidents/{incident_id}/attachments | Create, update, and delete incident attachments
[**UpdateIncidentIntegration**](IncidentsAPI.md#UpdateIncidentIntegration) | **Patch** /api/v2/incidents/{incident_id}/relationships/integrations/{integration_metadata_id} | Update an existing incident integration metadata
[**UpdateIncidentTodo**](IncidentsAPI.md#UpdateIncidentTodo) | **Patch** /api/v2/incidents/{incident_id}/relationships/todos/{todo_id} | Update an incident todo
[**UpdateIncidentType**](IncidentsAPI.md#UpdateIncidentType) | **Patch** /api/v2/incidents/config/types/{incident_type_id} | Update an incident type



## CreateIncident

> IncidentResponse CreateIncident(ctx).Body(body).Execute()

Create an incident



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
	body := *openapiclient.NewIncidentCreateRequest(*openapiclient.NewIncidentCreateData(*openapiclient.NewIncidentCreateAttributes(false, "A test incident title"), openapiclient.IncidentType("incidents"))) // IncidentCreateRequest | Incident payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.CreateIncident(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.CreateIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateIncident`: IncidentResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.CreateIncident`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**IncidentCreateRequest**](IncidentCreateRequest.md) | Incident payload. | 

### Return type

[**IncidentResponse**](IncidentResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateIncidentIntegration

> IncidentIntegrationMetadataResponse CreateIncidentIntegration(ctx, incidentId).Body(body).Execute()

Create an incident integration metadata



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	body := *openapiclient.NewIncidentIntegrationMetadataCreateRequest(*openapiclient.NewIncidentIntegrationMetadataCreateData(*openapiclient.NewIncidentIntegrationMetadataAttributes(int32(1), openapiclient.IncidentIntegrationMetadataMetadata{JiraIntegrationMetadata: openapiclient.NewJiraIntegrationMetadata([]openapiclient.JiraIntegrationMetadataIssuesItem{*openapiclient.NewJiraIntegrationMetadataIssuesItem("https://example.atlassian.net", "PROJ")})}), openapiclient.IncidentIntegrationMetadataType("incident_integrations"))) // IncidentIntegrationMetadataCreateRequest | Incident integration metadata payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.CreateIncidentIntegration(context.Background(), incidentId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.CreateIncidentIntegration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateIncidentIntegration`: IncidentIntegrationMetadataResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.CreateIncidentIntegration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateIncidentIntegrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**IncidentIntegrationMetadataCreateRequest**](IncidentIntegrationMetadataCreateRequest.md) | Incident integration metadata payload. | 

### Return type

[**IncidentIntegrationMetadataResponse**](IncidentIntegrationMetadataResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateIncidentTodo

> IncidentTodoResponse CreateIncidentTodo(ctx, incidentId).Body(body).Execute()

Create an incident todo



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	body := *openapiclient.NewIncidentTodoCreateRequest(*openapiclient.NewIncidentTodoCreateData(*openapiclient.NewIncidentTodoAttributes([]openapiclient.IncidentTodoAssignee{openapiclient.IncidentTodoAssignee{IncidentTodoAnonymousAssignee: openapiclient.NewIncidentTodoAnonymousAssignee("https://a.slack-edge.com/80588/img/slackbot_48.png", "USLACKBOT", "Slackbot", openapiclient.IncidentTodoAnonymousAssigneeSource("slack"))}}, "Restore lost data."), openapiclient.IncidentTodoType("incident_todos"))) // IncidentTodoCreateRequest | Incident todo payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.CreateIncidentTodo(context.Background(), incidentId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.CreateIncidentTodo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateIncidentTodo`: IncidentTodoResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.CreateIncidentTodo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateIncidentTodoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**IncidentTodoCreateRequest**](IncidentTodoCreateRequest.md) | Incident todo payload. | 

### Return type

[**IncidentTodoResponse**](IncidentTodoResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateIncidentType

> IncidentTypeResponse CreateIncidentType(ctx).Body(body).Execute()

Create an incident type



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
	body := *openapiclient.NewIncidentTypeCreateRequest(*openapiclient.NewIncidentTypeCreateData(*openapiclient.NewIncidentTypeAttributes("Security Incident"), openapiclient.IncidentTypeType("incident_types"))) // IncidentTypeCreateRequest | Incident type payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.CreateIncidentType(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.CreateIncidentType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateIncidentType`: IncidentTypeResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.CreateIncidentType`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateIncidentTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**IncidentTypeCreateRequest**](IncidentTypeCreateRequest.md) | Incident type payload. | 

### Return type

[**IncidentTypeResponse**](IncidentTypeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteIncident

> DeleteIncident(ctx, incidentId).Execute()

Delete an existing incident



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
	incidentId := "incidentId_example" // string | The UUID of the incident.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.IncidentsAPI.DeleteIncident(context.Background(), incidentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIncidentRequest struct via the builder pattern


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


## DeleteIncidentIntegration

> DeleteIncidentIntegration(ctx, incidentId, integrationMetadataId).Execute()

Delete an incident integration metadata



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	integrationMetadataId := "integrationMetadataId_example" // string | The UUID of the incident integration metadata.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.IncidentsAPI.DeleteIncidentIntegration(context.Background(), incidentId, integrationMetadataId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteIncidentIntegration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**integrationMetadataId** | **string** | The UUID of the incident integration metadata. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIncidentIntegrationRequest struct via the builder pattern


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


## DeleteIncidentTodo

> DeleteIncidentTodo(ctx, incidentId, todoId).Execute()

Delete an incident todo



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	todoId := "todoId_example" // string | The UUID of the incident todo.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.IncidentsAPI.DeleteIncidentTodo(context.Background(), incidentId, todoId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteIncidentTodo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**todoId** | **string** | The UUID of the incident todo. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIncidentTodoRequest struct via the builder pattern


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


## DeleteIncidentType

> DeleteIncidentType(ctx, incidentTypeId).Execute()

Delete an incident type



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
	incidentTypeId := "incidentTypeId_example" // string | The UUID of the incident type.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.IncidentsAPI.DeleteIncidentType(context.Background(), incidentTypeId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.DeleteIncidentType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentTypeId** | **string** | The UUID of the incident type. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteIncidentTypeRequest struct via the builder pattern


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


## GetIncident

> IncidentResponse GetIncident(ctx, incidentId).Include(include).Execute()

Get the details of an incident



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	include := []openapiclient.IncidentRelatedObject{openapiclient.IncidentRelatedObject("users")} // []IncidentRelatedObject | Specifies which types of related objects should be included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncident(context.Background(), incidentId).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncident`: IncidentResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncident`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | [**[]IncidentRelatedObject**](IncidentRelatedObject.md) | Specifies which types of related objects should be included in the response. | 

### Return type

[**IncidentResponse**](IncidentResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentIntegration

> IncidentIntegrationMetadataResponse GetIncidentIntegration(ctx, incidentId, integrationMetadataId).Execute()

Get incident integration metadata details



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	integrationMetadataId := "integrationMetadataId_example" // string | The UUID of the incident integration metadata.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentIntegration(context.Background(), incidentId, integrationMetadataId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentIntegration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentIntegration`: IncidentIntegrationMetadataResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentIntegration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**integrationMetadataId** | **string** | The UUID of the incident integration metadata. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentIntegrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**IncidentIntegrationMetadataResponse**](IncidentIntegrationMetadataResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentTodo

> IncidentTodoResponse GetIncidentTodo(ctx, incidentId, todoId).Execute()

Get incident todo details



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	todoId := "todoId_example" // string | The UUID of the incident todo.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentTodo(context.Background(), incidentId, todoId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentTodo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentTodo`: IncidentTodoResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentTodo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**todoId** | **string** | The UUID of the incident todo. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentTodoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**IncidentTodoResponse**](IncidentTodoResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetIncidentType

> IncidentTypeResponse GetIncidentType(ctx, incidentTypeId).Execute()

Get incident type details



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
	incidentTypeId := "incidentTypeId_example" // string | The UUID of the incident type.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.GetIncidentType(context.Background(), incidentTypeId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.GetIncidentType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetIncidentType`: IncidentTypeResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.GetIncidentType`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentTypeId** | **string** | The UUID of the incident type. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetIncidentTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**IncidentTypeResponse**](IncidentTypeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListIncidentAttachments

> IncidentAttachmentsResponse ListIncidentAttachments(ctx, incidentId).Include(include).FilterAttachmentType(filterAttachmentType).Execute()

Get a list of attachments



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	include := []openapiclient.IncidentAttachmentRelatedObject{openapiclient.IncidentAttachmentRelatedObject("users")} // []IncidentAttachmentRelatedObject | Specifies which types of related objects are included in the response. (optional)
	filterAttachmentType := []openapiclient.IncidentAttachmentAttachmentType{openapiclient.IncidentAttachmentAttachmentType("link")} // []IncidentAttachmentAttachmentType | Specifies which types of attachments are included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ListIncidentAttachments(context.Background(), incidentId).Include(include).FilterAttachmentType(filterAttachmentType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ListIncidentAttachments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListIncidentAttachments`: IncidentAttachmentsResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ListIncidentAttachments`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListIncidentAttachmentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **include** | [**[]IncidentAttachmentRelatedObject**](IncidentAttachmentRelatedObject.md) | Specifies which types of related objects are included in the response. | 
 **filterAttachmentType** | [**[]IncidentAttachmentAttachmentType**](IncidentAttachmentAttachmentType.md) | Specifies which types of attachments are included in the response. | 

### Return type

[**IncidentAttachmentsResponse**](IncidentAttachmentsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListIncidentIntegrations

> IncidentIntegrationMetadataListResponse ListIncidentIntegrations(ctx, incidentId).Execute()

Get a list of an incident's integration metadata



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
	incidentId := "incidentId_example" // string | The UUID of the incident.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ListIncidentIntegrations(context.Background(), incidentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ListIncidentIntegrations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListIncidentIntegrations`: IncidentIntegrationMetadataListResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ListIncidentIntegrations`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListIncidentIntegrationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**IncidentIntegrationMetadataListResponse**](IncidentIntegrationMetadataListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListIncidentTodos

> IncidentTodoListResponse ListIncidentTodos(ctx, incidentId).Execute()

Get a list of an incident's todos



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
	incidentId := "incidentId_example" // string | The UUID of the incident.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ListIncidentTodos(context.Background(), incidentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ListIncidentTodos``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListIncidentTodos`: IncidentTodoListResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ListIncidentTodos`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListIncidentTodosRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**IncidentTodoListResponse**](IncidentTodoListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListIncidentTypes

> IncidentTypeListResponse ListIncidentTypes(ctx).IncludeDeleted(includeDeleted).Execute()

Get a list of incident types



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
	includeDeleted := true // bool | Include deleted incident types in the response. (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ListIncidentTypes(context.Background()).IncludeDeleted(includeDeleted).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ListIncidentTypes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListIncidentTypes`: IncidentTypeListResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ListIncidentTypes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListIncidentTypesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **includeDeleted** | **bool** | Include deleted incident types in the response. | [default to false]

### Return type

[**IncidentTypeListResponse**](IncidentTypeListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListIncidents

> IncidentsResponse ListIncidents(ctx).Include(include).PageSize(pageSize).PageOffset(pageOffset).Execute()

Get a list of incidents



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
	include := []openapiclient.IncidentRelatedObject{openapiclient.IncidentRelatedObject("users")} // []IncidentRelatedObject | Specifies which types of related objects should be included in the response. (optional)
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.ListIncidents(context.Background()).Include(include).PageSize(pageSize).PageOffset(pageOffset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.ListIncidents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListIncidents`: IncidentsResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.ListIncidents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListIncidentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **include** | [**[]IncidentRelatedObject**](IncidentRelatedObject.md) | Specifies which types of related objects should be included in the response. | 
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]

### Return type

[**IncidentsResponse**](IncidentsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchIncidents

> IncidentSearchResponse SearchIncidents(ctx).Query(query).Include(include).Sort(sort).PageSize(pageSize).PageOffset(pageOffset).Execute()

Search for incidents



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
	query := "query_example" // string | Specifies which incidents should be returned. The query can contain any number of incident facets joined by `ANDs`, along with multiple values for each of those facets joined by `OR`s. For example: `state:active AND severity:(SEV-2 OR SEV-1)`.
	include := openapiclient.IncidentRelatedObject("users") // IncidentRelatedObject | Specifies which types of related objects should be included in the response. (optional)
	sort := openapiclient.IncidentSearchSortOrder("created") // IncidentSearchSortOrder | Specifies the order of returned incidents. (optional)
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.SearchIncidents(context.Background()).Query(query).Include(include).Sort(sort).PageSize(pageSize).PageOffset(pageOffset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.SearchIncidents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchIncidents`: IncidentSearchResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.SearchIncidents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchIncidentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **query** | **string** | Specifies which incidents should be returned. The query can contain any number of incident facets joined by &#x60;ANDs&#x60;, along with multiple values for each of those facets joined by &#x60;OR&#x60;s. For example: &#x60;state:active AND severity:(SEV-2 OR SEV-1)&#x60;. | 
 **include** | [**IncidentRelatedObject**](IncidentRelatedObject.md) | Specifies which types of related objects should be included in the response. | 
 **sort** | [**IncidentSearchSortOrder**](IncidentSearchSortOrder.md) | Specifies the order of returned incidents. | 
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]

### Return type

[**IncidentSearchResponse**](IncidentSearchResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIncident

> IncidentResponse UpdateIncident(ctx, incidentId).Body(body).Include(include).Execute()

Update an existing incident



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	body := *openapiclient.NewIncidentUpdateRequest(*openapiclient.NewIncidentUpdateData("00000000-0000-0000-4567-000000000000", openapiclient.IncidentType("incidents"))) // IncidentUpdateRequest | Incident Payload.
	include := []openapiclient.IncidentRelatedObject{openapiclient.IncidentRelatedObject("users")} // []IncidentRelatedObject | Specifies which types of related objects should be included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.UpdateIncident(context.Background(), incidentId).Body(body).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.UpdateIncident``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIncident`: IncidentResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.UpdateIncident`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIncidentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**IncidentUpdateRequest**](IncidentUpdateRequest.md) | Incident Payload. | 
 **include** | [**[]IncidentRelatedObject**](IncidentRelatedObject.md) | Specifies which types of related objects should be included in the response. | 

### Return type

[**IncidentResponse**](IncidentResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIncidentAttachments

> IncidentAttachmentUpdateResponse UpdateIncidentAttachments(ctx, incidentId).Body(body).Include(include).Execute()

Create, update, and delete incident attachments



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	body := *openapiclient.NewIncidentAttachmentUpdateRequest([]openapiclient.IncidentAttachmentUpdateData{*openapiclient.NewIncidentAttachmentUpdateData(openapiclient.IncidentAttachmentType("incident_attachments"))}) // IncidentAttachmentUpdateRequest | Incident Attachment Payload.
	include := []openapiclient.IncidentAttachmentRelatedObject{openapiclient.IncidentAttachmentRelatedObject("users")} // []IncidentAttachmentRelatedObject | Specifies which types of related objects are included in the response. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.UpdateIncidentAttachments(context.Background(), incidentId).Body(body).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.UpdateIncidentAttachments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIncidentAttachments`: IncidentAttachmentUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.UpdateIncidentAttachments`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIncidentAttachmentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**IncidentAttachmentUpdateRequest**](IncidentAttachmentUpdateRequest.md) | Incident Attachment Payload. | 
 **include** | [**[]IncidentAttachmentRelatedObject**](IncidentAttachmentRelatedObject.md) | Specifies which types of related objects are included in the response. | 

### Return type

[**IncidentAttachmentUpdateResponse**](IncidentAttachmentUpdateResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIncidentIntegration

> IncidentIntegrationMetadataResponse UpdateIncidentIntegration(ctx, incidentId, integrationMetadataId).Body(body).Execute()

Update an existing incident integration metadata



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	integrationMetadataId := "integrationMetadataId_example" // string | The UUID of the incident integration metadata.
	body := *openapiclient.NewIncidentIntegrationMetadataPatchRequest(*openapiclient.NewIncidentIntegrationMetadataPatchData(*openapiclient.NewIncidentIntegrationMetadataAttributes(int32(1), openapiclient.IncidentIntegrationMetadataMetadata{JiraIntegrationMetadata: openapiclient.NewJiraIntegrationMetadata([]openapiclient.JiraIntegrationMetadataIssuesItem{*openapiclient.NewJiraIntegrationMetadataIssuesItem("https://example.atlassian.net", "PROJ")})}), openapiclient.IncidentIntegrationMetadataType("incident_integrations"))) // IncidentIntegrationMetadataPatchRequest | Incident integration metadata payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.UpdateIncidentIntegration(context.Background(), incidentId, integrationMetadataId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.UpdateIncidentIntegration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIncidentIntegration`: IncidentIntegrationMetadataResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.UpdateIncidentIntegration`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**integrationMetadataId** | **string** | The UUID of the incident integration metadata. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIncidentIntegrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**IncidentIntegrationMetadataPatchRequest**](IncidentIntegrationMetadataPatchRequest.md) | Incident integration metadata payload. | 

### Return type

[**IncidentIntegrationMetadataResponse**](IncidentIntegrationMetadataResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIncidentTodo

> IncidentTodoResponse UpdateIncidentTodo(ctx, incidentId, todoId).Body(body).Execute()

Update an incident todo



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
	incidentId := "incidentId_example" // string | The UUID of the incident.
	todoId := "todoId_example" // string | The UUID of the incident todo.
	body := *openapiclient.NewIncidentTodoPatchRequest(*openapiclient.NewIncidentTodoPatchData(*openapiclient.NewIncidentTodoAttributes([]openapiclient.IncidentTodoAssignee{openapiclient.IncidentTodoAssignee{IncidentTodoAnonymousAssignee: openapiclient.NewIncidentTodoAnonymousAssignee("https://a.slack-edge.com/80588/img/slackbot_48.png", "USLACKBOT", "Slackbot", openapiclient.IncidentTodoAnonymousAssigneeSource("slack"))}}, "Restore lost data."), openapiclient.IncidentTodoType("incident_todos"))) // IncidentTodoPatchRequest | Incident todo payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.UpdateIncidentTodo(context.Background(), incidentId, todoId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.UpdateIncidentTodo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIncidentTodo`: IncidentTodoResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.UpdateIncidentTodo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentId** | **string** | The UUID of the incident. | 
**todoId** | **string** | The UUID of the incident todo. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIncidentTodoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**IncidentTodoPatchRequest**](IncidentTodoPatchRequest.md) | Incident todo payload. | 

### Return type

[**IncidentTodoResponse**](IncidentTodoResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateIncidentType

> IncidentTypeResponse UpdateIncidentType(ctx, incidentTypeId).Body(body).Execute()

Update an incident type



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
	incidentTypeId := "incidentTypeId_example" // string | The UUID of the incident type.
	body := *openapiclient.NewIncidentTypePatchRequest(*openapiclient.NewIncidentTypePatchData(*openapiclient.NewIncidentTypeUpdateAttributes(), "00000000-0000-0000-0000-000000000000", openapiclient.IncidentTypeType("incident_types"))) // IncidentTypePatchRequest | Incident type payload.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IncidentsAPI.UpdateIncidentType(context.Background(), incidentTypeId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IncidentsAPI.UpdateIncidentType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateIncidentType`: IncidentTypeResponse
	fmt.Fprintf(os.Stdout, "Response from `IncidentsAPI.UpdateIncidentType`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**incidentTypeId** | **string** | The UUID of the incident type. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateIncidentTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**IncidentTypePatchRequest**](IncidentTypePatchRequest.md) | Incident type payload. | 

### Return type

[**IncidentTypeResponse**](IncidentTypeResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

