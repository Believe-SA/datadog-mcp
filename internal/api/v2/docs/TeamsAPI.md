# \TeamsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddMemberTeam**](TeamsAPI.md#AddMemberTeam) | **Post** /api/v2/team/{super_team_id}/member_teams | Add a member team
[**CreateTeam**](TeamsAPI.md#CreateTeam) | **Post** /api/v2/team | Create a team
[**CreateTeamLink**](TeamsAPI.md#CreateTeamLink) | **Post** /api/v2/team/{team_id}/links | Create a team link
[**CreateTeamMembership**](TeamsAPI.md#CreateTeamMembership) | **Post** /api/v2/team/{team_id}/memberships | Add a user to a team
[**DeleteTeam**](TeamsAPI.md#DeleteTeam) | **Delete** /api/v2/team/{team_id} | Remove a team
[**DeleteTeamLink**](TeamsAPI.md#DeleteTeamLink) | **Delete** /api/v2/team/{team_id}/links/{link_id} | Remove a team link
[**DeleteTeamMembership**](TeamsAPI.md#DeleteTeamMembership) | **Delete** /api/v2/team/{team_id}/memberships/{user_id} | Remove a user from a team
[**GetTeam**](TeamsAPI.md#GetTeam) | **Get** /api/v2/team/{team_id} | Get a team
[**GetTeamLink**](TeamsAPI.md#GetTeamLink) | **Get** /api/v2/team/{team_id}/links/{link_id} | Get a team link
[**GetTeamLinks**](TeamsAPI.md#GetTeamLinks) | **Get** /api/v2/team/{team_id}/links | Get links for a team
[**GetTeamMemberships**](TeamsAPI.md#GetTeamMemberships) | **Get** /api/v2/team/{team_id}/memberships | Get team memberships
[**GetTeamPermissionSettings**](TeamsAPI.md#GetTeamPermissionSettings) | **Get** /api/v2/team/{team_id}/permission-settings | Get permission settings for a team
[**GetUserMemberships**](TeamsAPI.md#GetUserMemberships) | **Get** /api/v2/users/{user_uuid}/memberships | Get user memberships
[**ListMemberTeams**](TeamsAPI.md#ListMemberTeams) | **Get** /api/v2/team/{super_team_id}/member_teams | Get all member teams
[**ListTeams**](TeamsAPI.md#ListTeams) | **Get** /api/v2/team | Get all teams
[**RemoveMemberTeam**](TeamsAPI.md#RemoveMemberTeam) | **Delete** /api/v2/team/{super_team_id}/member_teams/{member_team_id} | Remove a member team
[**SyncTeams**](TeamsAPI.md#SyncTeams) | **Post** /api/v2/team/sync | Link Teams with GitHub Teams
[**UpdateTeam**](TeamsAPI.md#UpdateTeam) | **Patch** /api/v2/team/{team_id} | Update a team
[**UpdateTeamLink**](TeamsAPI.md#UpdateTeamLink) | **Patch** /api/v2/team/{team_id}/links/{link_id} | Update a team link
[**UpdateTeamMembership**](TeamsAPI.md#UpdateTeamMembership) | **Patch** /api/v2/team/{team_id}/memberships/{user_id} | Update a user&#39;s membership attributes on a team
[**UpdateTeamPermissionSetting**](TeamsAPI.md#UpdateTeamPermissionSetting) | **Put** /api/v2/team/{team_id}/permission-settings/{action} | Update permission setting for team



## AddMemberTeam

> AddMemberTeam(ctx, superTeamId).AddMemberTeamRequest(addMemberTeamRequest).Execute()

Add a member team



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
	superTeamId := "superTeamId_example" // string | None
	addMemberTeamRequest := *openapiclient.NewAddMemberTeamRequest(*openapiclient.NewMemberTeam("aeadc05e-98a8-11ec-ac2c-da7ad0900001", openapiclient.MemberTeamType("member_teams"))) // AddMemberTeamRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.AddMemberTeam(context.Background(), superTeamId).AddMemberTeamRequest(addMemberTeamRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.AddMemberTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**superTeamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddMemberTeamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **addMemberTeamRequest** | [**AddMemberTeamRequest**](AddMemberTeamRequest.md) |  | 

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


## CreateTeam

> TeamResponse CreateTeam(ctx).Body(body).Execute()

Create a team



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
	body := *openapiclient.NewTeamCreateRequest(*openapiclient.NewTeamCreate(*openapiclient.NewTeamCreateAttributes("example-team", "Example Team"), openapiclient.TeamType("team"))) // TeamCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.CreateTeam(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.CreateTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTeam`: TeamResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.CreateTeam`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateTeamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**TeamCreateRequest**](TeamCreateRequest.md) |  | 

### Return type

[**TeamResponse**](TeamResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateTeamLink

> TeamLinkResponse CreateTeamLink(ctx, teamId).Body(body).Execute()

Create a team link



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
	teamId := "teamId_example" // string | None
	body := *openapiclient.NewTeamLinkCreateRequest(*openapiclient.NewTeamLinkCreate(*openapiclient.NewTeamLinkAttributes("Link label", "https://example.com"), openapiclient.TeamLinkType("team_links"))) // TeamLinkCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.CreateTeamLink(context.Background(), teamId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.CreateTeamLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTeamLink`: TeamLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.CreateTeamLink`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateTeamLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**TeamLinkCreateRequest**](TeamLinkCreateRequest.md) |  | 

### Return type

[**TeamLinkResponse**](TeamLinkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateTeamMembership

> UserTeamResponse CreateTeamMembership(ctx, teamId).Body(body).Execute()

Add a user to a team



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
	teamId := "teamId_example" // string | None
	body := *openapiclient.NewUserTeamRequest(*openapiclient.NewUserTeamCreate(openapiclient.UserTeamType("team_memberships"))) // UserTeamRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.CreateTeamMembership(context.Background(), teamId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.CreateTeamMembership``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTeamMembership`: UserTeamResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.CreateTeamMembership`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateTeamMembershipRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UserTeamRequest**](UserTeamRequest.md) |  | 

### Return type

[**UserTeamResponse**](UserTeamResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTeam

> DeleteTeam(ctx, teamId).Execute()

Remove a team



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
	teamId := "teamId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.DeleteTeam(context.Background(), teamId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.DeleteTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTeamRequest struct via the builder pattern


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


## DeleteTeamLink

> DeleteTeamLink(ctx, teamId, linkId).Execute()

Remove a team link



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
	teamId := "teamId_example" // string | None
	linkId := "linkId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.DeleteTeamLink(context.Background(), teamId, linkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.DeleteTeamLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**linkId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTeamLinkRequest struct via the builder pattern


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


## DeleteTeamMembership

> DeleteTeamMembership(ctx, teamId, userId).Execute()

Remove a user from a team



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
	teamId := "teamId_example" // string | None
	userId := "userId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.DeleteTeamMembership(context.Background(), teamId, userId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.DeleteTeamMembership``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**userId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTeamMembershipRequest struct via the builder pattern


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


## GetTeam

> TeamResponse GetTeam(ctx, teamId).Execute()

Get a team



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
	teamId := "teamId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetTeam(context.Background(), teamId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeam`: TeamResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetTeam`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**TeamResponse**](TeamResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTeamLink

> TeamLinkResponse GetTeamLink(ctx, teamId, linkId).Execute()

Get a team link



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
	teamId := "teamId_example" // string | None
	linkId := "linkId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetTeamLink(context.Background(), teamId, linkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetTeamLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeamLink`: TeamLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetTeamLink`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**linkId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**TeamLinkResponse**](TeamLinkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTeamLinks

> TeamLinksResponse GetTeamLinks(ctx, teamId).Execute()

Get links for a team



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
	teamId := "teamId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetTeamLinks(context.Background(), teamId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetTeamLinks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeamLinks`: TeamLinksResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetTeamLinks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamLinksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**TeamLinksResponse**](TeamLinksResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTeamMemberships

> UserTeamsResponse GetTeamMemberships(ctx, teamId).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterKeyword(filterKeyword).Execute()

Get team memberships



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
	teamId := "teamId_example" // string | None
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	sort := openapiclient.GetTeamMembershipsSort("manager_name") // GetTeamMembershipsSort | Specifies the order of returned team memberships (optional)
	filterKeyword := "filterKeyword_example" // string | Search query, can be user email or name (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetTeamMemberships(context.Background(), teamId).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterKeyword(filterKeyword).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetTeamMemberships``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeamMemberships`: UserTeamsResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetTeamMemberships`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamMembershipsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sort** | [**GetTeamMembershipsSort**](GetTeamMembershipsSort.md) | Specifies the order of returned team memberships | 
 **filterKeyword** | **string** | Search query, can be user email or name | 

### Return type

[**UserTeamsResponse**](UserTeamsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetTeamPermissionSettings

> TeamPermissionSettingsResponse GetTeamPermissionSettings(ctx, teamId).Execute()

Get permission settings for a team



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
	teamId := "teamId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetTeamPermissionSettings(context.Background(), teamId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetTeamPermissionSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTeamPermissionSettings`: TeamPermissionSettingsResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetTeamPermissionSettings`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTeamPermissionSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**TeamPermissionSettingsResponse**](TeamPermissionSettingsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetUserMemberships

> UserTeamsResponse GetUserMemberships(ctx, userUuid).Execute()

Get user memberships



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
	userUuid := "userUuid_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.GetUserMemberships(context.Background(), userUuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.GetUserMemberships``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetUserMemberships`: UserTeamsResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.GetUserMemberships`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**userUuid** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetUserMembershipsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**UserTeamsResponse**](UserTeamsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMemberTeams

> TeamsResponse ListMemberTeams(ctx, superTeamId).PageSize(pageSize).PageNumber(pageNumber).FieldsTeam(fieldsTeam).Execute()

Get all member teams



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
	superTeamId := "superTeamId_example" // string | None
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	fieldsTeam := []openapiclient.TeamsField{openapiclient.TeamsField("id")} // []TeamsField | List of fields that need to be fetched. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.ListMemberTeams(context.Background(), superTeamId).PageSize(pageSize).PageNumber(pageNumber).FieldsTeam(fieldsTeam).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.ListMemberTeams``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMemberTeams`: TeamsResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.ListMemberTeams`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**superTeamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMemberTeamsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **fieldsTeam** | [**[]TeamsField**](TeamsField.md) | List of fields that need to be fetched. | 

### Return type

[**TeamsResponse**](TeamsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListTeams

> TeamsResponse ListTeams(ctx).PageNumber(pageNumber).PageSize(pageSize).Sort(sort).Include(include).FilterKeyword(filterKeyword).FilterMe(filterMe).FieldsTeam(fieldsTeam).Execute()

Get all teams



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
	pageNumber := int64(0) // int64 | Specific page number to return. (optional) (default to 0)
	pageSize := int64(10) // int64 | Size for a given page. The maximum allowed value is 100. (optional) (default to 10)
	sort := openapiclient.ListTeamsSort("name") // ListTeamsSort | Specifies the order of the returned teams (optional)
	include := []openapiclient.ListTeamsInclude{openapiclient.ListTeamsInclude("team_links")} // []ListTeamsInclude | Included related resources optionally requested. Allowed enum values: `team_links, user_team_permissions` (optional)
	filterKeyword := "filterKeyword_example" // string | Search query. Can be team name, team handle, or email of team member (optional)
	filterMe := true // bool | When true, only returns teams the current user belongs to (optional)
	fieldsTeam := []openapiclient.TeamsField{openapiclient.TeamsField("id")} // []TeamsField | List of fields that need to be fetched. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.ListTeams(context.Background()).PageNumber(pageNumber).PageSize(pageSize).Sort(sort).Include(include).FilterKeyword(filterKeyword).FilterMe(filterMe).FieldsTeam(fieldsTeam).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.ListTeams``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTeams`: TeamsResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.ListTeams`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListTeamsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **sort** | [**ListTeamsSort**](ListTeamsSort.md) | Specifies the order of the returned teams | 
 **include** | [**[]ListTeamsInclude**](ListTeamsInclude.md) | Included related resources optionally requested. Allowed enum values: &#x60;team_links, user_team_permissions&#x60; | 
 **filterKeyword** | **string** | Search query. Can be team name, team handle, or email of team member | 
 **filterMe** | **bool** | When true, only returns teams the current user belongs to | 
 **fieldsTeam** | [**[]TeamsField**](TeamsField.md) | List of fields that need to be fetched. | 

### Return type

[**TeamsResponse**](TeamsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveMemberTeam

> RemoveMemberTeam(ctx, superTeamId, memberTeamId).Execute()

Remove a member team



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
	superTeamId := "superTeamId_example" // string | None
	memberTeamId := "memberTeamId_example" // string | None

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.RemoveMemberTeam(context.Background(), superTeamId, memberTeamId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.RemoveMemberTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**superTeamId** | **string** | None | 
**memberTeamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveMemberTeamRequest struct via the builder pattern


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


## SyncTeams

> SyncTeams(ctx).Body(body).Execute()

Link Teams with GitHub Teams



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
	body := *openapiclient.NewTeamSyncRequest(*openapiclient.NewTeamSyncData(*openapiclient.NewTeamSyncAttributes(openapiclient.TeamSyncAttributesSource("github"), openapiclient.TeamSyncAttributesType("link")), openapiclient.TeamSyncBulkType("team_sync_bulk"))) // TeamSyncRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.TeamsAPI.SyncTeams(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.SyncTeams``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSyncTeamsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**TeamSyncRequest**](TeamSyncRequest.md) |  | 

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


## UpdateTeam

> TeamResponse UpdateTeam(ctx, teamId).Body(body).Execute()

Update a team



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
	teamId := "teamId_example" // string | None
	body := *openapiclient.NewTeamUpdateRequest(*openapiclient.NewTeamUpdate(*openapiclient.NewTeamUpdateAttributes("example-team", "Example Team"), openapiclient.TeamType("team"))) // TeamUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.UpdateTeam(context.Background(), teamId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.UpdateTeam``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTeam`: TeamResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.UpdateTeam`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTeamRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**TeamUpdateRequest**](TeamUpdateRequest.md) |  | 

### Return type

[**TeamResponse**](TeamResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTeamLink

> TeamLinkResponse UpdateTeamLink(ctx, teamId, linkId).Body(body).Execute()

Update a team link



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
	teamId := "teamId_example" // string | None
	linkId := "linkId_example" // string | None
	body := *openapiclient.NewTeamLinkCreateRequest(*openapiclient.NewTeamLinkCreate(*openapiclient.NewTeamLinkAttributes("Link label", "https://example.com"), openapiclient.TeamLinkType("team_links"))) // TeamLinkCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.UpdateTeamLink(context.Background(), teamId, linkId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.UpdateTeamLink``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTeamLink`: TeamLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.UpdateTeamLink`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**linkId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTeamLinkRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**TeamLinkCreateRequest**](TeamLinkCreateRequest.md) |  | 

### Return type

[**TeamLinkResponse**](TeamLinkResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTeamMembership

> UserTeamResponse UpdateTeamMembership(ctx, teamId, userId).Body(body).Execute()

Update a user's membership attributes on a team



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
	teamId := "teamId_example" // string | None
	userId := "userId_example" // string | None
	body := *openapiclient.NewUserTeamUpdateRequest(*openapiclient.NewUserTeamUpdate(openapiclient.UserTeamType("team_memberships"))) // UserTeamUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.UpdateTeamMembership(context.Background(), teamId, userId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.UpdateTeamMembership``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTeamMembership`: UserTeamResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.UpdateTeamMembership`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**userId** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTeamMembershipRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UserTeamUpdateRequest**](UserTeamUpdateRequest.md) |  | 

### Return type

[**UserTeamResponse**](UserTeamResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateTeamPermissionSetting

> TeamPermissionSettingResponse UpdateTeamPermissionSetting(ctx, teamId, action).Body(body).Execute()

Update permission setting for team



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
	teamId := "teamId_example" // string | None
	action := "action_example" // string | None
	body := *openapiclient.NewTeamPermissionSettingUpdateRequest(*openapiclient.NewTeamPermissionSettingUpdate(openapiclient.TeamPermissionSettingType("team_permission_settings"))) // TeamPermissionSettingUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TeamsAPI.UpdateTeamPermissionSetting(context.Background(), teamId, action).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TeamsAPI.UpdateTeamPermissionSetting``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTeamPermissionSetting`: TeamPermissionSettingResponse
	fmt.Fprintf(os.Stdout, "Response from `TeamsAPI.UpdateTeamPermissionSetting`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**teamId** | **string** | None | 
**action** | **string** | None | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTeamPermissionSettingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**TeamPermissionSettingUpdateRequest**](TeamPermissionSettingUpdateRequest.md) |  | 

### Return type

[**TeamPermissionSettingResponse**](TeamPermissionSettingResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

