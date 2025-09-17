# \AppBuilderAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateApp**](AppBuilderAPI.md#CreateApp) | **Post** /api/v2/app-builder/apps | Create App
[**DeleteApp**](AppBuilderAPI.md#DeleteApp) | **Delete** /api/v2/app-builder/apps/{app_id} | Delete App
[**DeleteApps**](AppBuilderAPI.md#DeleteApps) | **Delete** /api/v2/app-builder/apps | Delete Multiple Apps
[**GetApp**](AppBuilderAPI.md#GetApp) | **Get** /api/v2/app-builder/apps/{app_id} | Get App
[**ListApps**](AppBuilderAPI.md#ListApps) | **Get** /api/v2/app-builder/apps | List Apps
[**PublishApp**](AppBuilderAPI.md#PublishApp) | **Post** /api/v2/app-builder/apps/{app_id}/deployment | Publish App
[**UnpublishApp**](AppBuilderAPI.md#UnpublishApp) | **Delete** /api/v2/app-builder/apps/{app_id}/deployment | Unpublish App
[**UpdateApp**](AppBuilderAPI.md#UpdateApp) | **Patch** /api/v2/app-builder/apps/{app_id} | Update App



## CreateApp

> CreateAppResponse CreateApp(ctx).CreateAppRequest(createAppRequest).Execute()

Create App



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
	createAppRequest := *openapiclient.NewCreateAppRequest() // CreateAppRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.CreateApp(context.Background()).CreateAppRequest(createAppRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.CreateApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateApp`: CreateAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.CreateApp`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createAppRequest** | [**CreateAppRequest**](CreateAppRequest.md) |  | 

### Return type

[**CreateAppResponse**](CreateAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteApp

> DeleteAppResponse DeleteApp(ctx, appId).Execute()

Delete App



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
	appId := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | The ID of the app to delete.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.DeleteApp(context.Background(), appId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.DeleteApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteApp`: DeleteAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.DeleteApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | The ID of the app to delete. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeleteAppResponse**](DeleteAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteApps

> DeleteAppsResponse DeleteApps(ctx).DeleteAppsRequest(deleteAppsRequest).Execute()

Delete Multiple Apps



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
	deleteAppsRequest := *openapiclient.NewDeleteAppsRequest() // DeleteAppsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.DeleteApps(context.Background()).DeleteAppsRequest(deleteAppsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.DeleteApps``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteApps`: DeleteAppsResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.DeleteApps`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAppsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteAppsRequest** | [**DeleteAppsRequest**](DeleteAppsRequest.md) |  | 

### Return type

[**DeleteAppsResponse**](DeleteAppsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApp

> GetAppResponse GetApp(ctx, appId).Version(version).Execute()

Get App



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
	appId := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | The ID of the app to retrieve.
	version := "version_example" // string | The version number of the app to retrieve. If not specified, the latest version is returned. Version numbers start at 1 and increment with each update. The special values `latest` and `deployed` can be used to retrieve the latest version or the published version, respectively. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.GetApp(context.Background(), appId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.GetApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApp`: GetAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.GetApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | The ID of the app to retrieve. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | The version number of the app to retrieve. If not specified, the latest version is returned. Version numbers start at 1 and increment with each update. The special values &#x60;latest&#x60; and &#x60;deployed&#x60; can be used to retrieve the latest version or the published version, respectively. | 

### Return type

[**GetAppResponse**](GetAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApps

> ListAppsResponse ListApps(ctx).Limit(limit).Page(page).FilterUserName(filterUserName).FilterUserUuid(filterUserUuid).FilterName(filterName).FilterQuery(filterQuery).FilterDeployed(filterDeployed).FilterTags(filterTags).FilterFavorite(filterFavorite).FilterSelfService(filterSelfService).Sort(sort).Execute()

List Apps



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
	limit := int64(789) // int64 | The number of apps to return per page. (optional)
	page := int64(789) // int64 | The page number to return. (optional)
	filterUserName := "filterUserName_example" // string | Filter apps by the app creator. Usually the user's email. (optional)
	filterUserUuid := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | Filter apps by the app creator's UUID. (optional)
	filterName := "filterName_example" // string | Filter by app name. (optional)
	filterQuery := "filterQuery_example" // string | Filter apps by the app name or the app creator. (optional)
	filterDeployed := true // bool | Filter apps by whether they are published. (optional)
	filterTags := "filterTags_example" // string | Filter apps by tags. (optional)
	filterFavorite := true // bool | Filter apps by whether you have added them to your favorites. (optional)
	filterSelfService := true // bool | Filter apps by whether they are enabled for self-service. (optional)
	sort := []openapiclient.AppsSortField{openapiclient.AppsSortField("name")} // []AppsSortField | The fields and direction to sort apps by. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.ListApps(context.Background()).Limit(limit).Page(page).FilterUserName(filterUserName).FilterUserUuid(filterUserUuid).FilterName(filterName).FilterQuery(filterQuery).FilterDeployed(filterDeployed).FilterTags(filterTags).FilterFavorite(filterFavorite).FilterSelfService(filterSelfService).Sort(sort).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.ListApps``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApps`: ListAppsResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.ListApps`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAppsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int64** | The number of apps to return per page. | 
 **page** | **int64** | The page number to return. | 
 **filterUserName** | **string** | Filter apps by the app creator. Usually the user&#39;s email. | 
 **filterUserUuid** | **string** | Filter apps by the app creator&#39;s UUID. | 
 **filterName** | **string** | Filter by app name. | 
 **filterQuery** | **string** | Filter apps by the app name or the app creator. | 
 **filterDeployed** | **bool** | Filter apps by whether they are published. | 
 **filterTags** | **string** | Filter apps by tags. | 
 **filterFavorite** | **bool** | Filter apps by whether you have added them to your favorites. | 
 **filterSelfService** | **bool** | Filter apps by whether they are enabled for self-service. | 
 **sort** | [**[]AppsSortField**](AppsSortField.md) | The fields and direction to sort apps by. | 

### Return type

[**ListAppsResponse**](ListAppsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PublishApp

> PublishAppResponse PublishApp(ctx, appId).Execute()

Publish App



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
	appId := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | The ID of the app to publish.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.PublishApp(context.Background(), appId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.PublishApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PublishApp`: PublishAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.PublishApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | The ID of the app to publish. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPublishAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PublishAppResponse**](PublishAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UnpublishApp

> UnpublishAppResponse UnpublishApp(ctx, appId).Execute()

Unpublish App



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
	appId := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | The ID of the app to unpublish.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.UnpublishApp(context.Background(), appId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.UnpublishApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UnpublishApp`: UnpublishAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.UnpublishApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | The ID of the app to unpublish. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUnpublishAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**UnpublishAppResponse**](UnpublishAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateApp

> UpdateAppResponse UpdateApp(ctx, appId).UpdateAppRequest(updateAppRequest).Execute()

Update App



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
	appId := "65bb1f25-52e1-4510-9f8d-22d1516ed693" // string | The ID of the app to update.
	updateAppRequest := *openapiclient.NewUpdateAppRequest() // UpdateAppRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AppBuilderAPI.UpdateApp(context.Background(), appId).UpdateAppRequest(updateAppRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AppBuilderAPI.UpdateApp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateApp`: UpdateAppResponse
	fmt.Fprintf(os.Stdout, "Response from `AppBuilderAPI.UpdateApp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**appId** | **string** | The ID of the app to update. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAppRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateAppRequest** | [**UpdateAppRequest**](UpdateAppRequest.md) |  | 

### Return type

[**UpdateAppResponse**](UpdateAppResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

