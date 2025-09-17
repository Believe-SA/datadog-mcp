# \NetworkDeviceMonitoringAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetDevice**](NetworkDeviceMonitoringAPI.md#GetDevice) | **Get** /api/v2/ndm/devices/{device_id} | Get the device details
[**GetInterfaces**](NetworkDeviceMonitoringAPI.md#GetInterfaces) | **Get** /api/v2/ndm/interfaces | Get the list of interfaces of the device
[**ListDeviceUserTags**](NetworkDeviceMonitoringAPI.md#ListDeviceUserTags) | **Get** /api/v2/ndm/tags/devices/{device_id} | Get the list of tags for a device
[**ListDevices**](NetworkDeviceMonitoringAPI.md#ListDevices) | **Get** /api/v2/ndm/devices | Get the list of devices
[**UpdateDeviceUserTags**](NetworkDeviceMonitoringAPI.md#UpdateDeviceUserTags) | **Patch** /api/v2/ndm/tags/devices/{device_id} | Update the tags for a device



## GetDevice

> GetDeviceResponse GetDevice(ctx, deviceId).Execute()

Get the device details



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
	deviceId := "example:1.2.3.4" // string | The id of the device to fetch.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NetworkDeviceMonitoringAPI.GetDevice(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NetworkDeviceMonitoringAPI.GetDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDevice`: GetDeviceResponse
	fmt.Fprintf(os.Stdout, "Response from `NetworkDeviceMonitoringAPI.GetDevice`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | The id of the device to fetch. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetDeviceResponse**](GetDeviceResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetInterfaces

> GetInterfacesResponse GetInterfaces(ctx).DeviceId(deviceId).GetIpAddresses(getIpAddresses).Execute()

Get the list of interfaces of the device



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
	deviceId := "example:1.2.3.4" // string | The ID of the device to get interfaces from.
	getIpAddresses := true // bool | Whether to get the IP addresses of the interfaces. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NetworkDeviceMonitoringAPI.GetInterfaces(context.Background()).DeviceId(deviceId).GetIpAddresses(getIpAddresses).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NetworkDeviceMonitoringAPI.GetInterfaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetInterfaces`: GetInterfacesResponse
	fmt.Fprintf(os.Stdout, "Response from `NetworkDeviceMonitoringAPI.GetInterfaces`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetInterfacesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deviceId** | **string** | The ID of the device to get interfaces from. | 
 **getIpAddresses** | **bool** | Whether to get the IP addresses of the interfaces. | 

### Return type

[**GetInterfacesResponse**](GetInterfacesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDeviceUserTags

> ListTagsResponse ListDeviceUserTags(ctx, deviceId).Execute()

Get the list of tags for a device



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
	deviceId := "example:1.2.3.4" // string | The id of the device to fetch tags for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NetworkDeviceMonitoringAPI.ListDeviceUserTags(context.Background(), deviceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NetworkDeviceMonitoringAPI.ListDeviceUserTags``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDeviceUserTags`: ListTagsResponse
	fmt.Fprintf(os.Stdout, "Response from `NetworkDeviceMonitoringAPI.ListDeviceUserTags`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | The id of the device to fetch tags for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListDeviceUserTagsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ListTagsResponse**](ListTagsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDevices

> ListDevicesResponse ListDevices(ctx).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterTag(filterTag).Execute()

Get the list of devices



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
	sort := "status" // string | The field to sort the devices by. (optional)
	filterTag := "status:ok" // string | Filter devices by tag. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NetworkDeviceMonitoringAPI.ListDevices(context.Background()).PageSize(pageSize).PageNumber(pageNumber).Sort(sort).FilterTag(filterTag).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NetworkDeviceMonitoringAPI.ListDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDevices`: ListDevicesResponse
	fmt.Fprintf(os.Stdout, "Response from `NetworkDeviceMonitoringAPI.ListDevices`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageSize** | **int64** | Size for a given page. The maximum allowed value is 100. | [default to 10]
 **pageNumber** | **int64** | Specific page number to return. | [default to 0]
 **sort** | **string** | The field to sort the devices by. | 
 **filterTag** | **string** | Filter devices by tag. | 

### Return type

[**ListDevicesResponse**](ListDevicesResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDeviceUserTags

> ListTagsResponse UpdateDeviceUserTags(ctx, deviceId).ListTagsResponse(listTagsResponse).Execute()

Update the tags for a device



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
	deviceId := "example:1.2.3.4" // string | The id of the device to update tags for.
	listTagsResponse := *openapiclient.NewListTagsResponse() // ListTagsResponse | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NetworkDeviceMonitoringAPI.UpdateDeviceUserTags(context.Background(), deviceId).ListTagsResponse(listTagsResponse).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NetworkDeviceMonitoringAPI.UpdateDeviceUserTags``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDeviceUserTags`: ListTagsResponse
	fmt.Fprintf(os.Stdout, "Response from `NetworkDeviceMonitoringAPI.UpdateDeviceUserTags`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**deviceId** | **string** | The id of the device to update tags for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDeviceUserTagsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **listTagsResponse** | [**ListTagsResponse**](ListTagsResponse.md) |  | 

### Return type

[**ListTagsResponse**](ListTagsResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

