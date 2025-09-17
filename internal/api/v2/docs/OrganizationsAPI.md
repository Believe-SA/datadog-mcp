# \OrganizationsAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetOrgConfig**](OrganizationsAPI.md#GetOrgConfig) | **Get** /api/v2/org_configs/{org_config_name} | Get a specific Org Config value
[**ListOrgConfigs**](OrganizationsAPI.md#ListOrgConfigs) | **Get** /api/v2/org_configs | List Org Configs
[**UpdateOrgConfig**](OrganizationsAPI.md#UpdateOrgConfig) | **Patch** /api/v2/org_configs/{org_config_name} | Update a specific Org Config
[**UploadIdPMetadata**](OrganizationsAPI.md#UploadIdPMetadata) | **Post** /api/v2/saml_configurations/idp_metadata | Upload IdP metadata



## GetOrgConfig

> OrgConfigGetResponse GetOrgConfig(ctx, orgConfigName).Execute()

Get a specific Org Config value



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
	orgConfigName := "monitor_timezone" // string | The name of an Org Config.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OrganizationsAPI.GetOrgConfig(context.Background(), orgConfigName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationsAPI.GetOrgConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetOrgConfig`: OrgConfigGetResponse
	fmt.Fprintf(os.Stdout, "Response from `OrganizationsAPI.GetOrgConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgConfigName** | **string** | The name of an Org Config. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetOrgConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OrgConfigGetResponse**](OrgConfigGetResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOrgConfigs

> OrgConfigListResponse ListOrgConfigs(ctx).Execute()

List Org Configs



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
	resp, r, err := apiClient.OrganizationsAPI.ListOrgConfigs(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationsAPI.ListOrgConfigs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOrgConfigs`: OrgConfigListResponse
	fmt.Fprintf(os.Stdout, "Response from `OrganizationsAPI.ListOrgConfigs`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListOrgConfigsRequest struct via the builder pattern


### Return type

[**OrgConfigListResponse**](OrgConfigListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateOrgConfig

> OrgConfigGetResponse UpdateOrgConfig(ctx, orgConfigName).OrgConfigWriteRequest(orgConfigWriteRequest).Execute()

Update a specific Org Config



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
	orgConfigName := "monitor_timezone" // string | The name of an Org Config.
	orgConfigWriteRequest := *openapiclient.NewOrgConfigWriteRequest(*openapiclient.NewOrgConfigWrite(*openapiclient.NewOrgConfigWriteAttributes(interface{}(123)), openapiclient.OrgConfigType("org_configs"))) // OrgConfigWriteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OrganizationsAPI.UpdateOrgConfig(context.Background(), orgConfigName).OrgConfigWriteRequest(orgConfigWriteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationsAPI.UpdateOrgConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateOrgConfig`: OrgConfigGetResponse
	fmt.Fprintf(os.Stdout, "Response from `OrganizationsAPI.UpdateOrgConfig`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgConfigName** | **string** | The name of an Org Config. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateOrgConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **orgConfigWriteRequest** | [**OrgConfigWriteRequest**](OrgConfigWriteRequest.md) |  | 

### Return type

[**OrgConfigGetResponse**](OrgConfigGetResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UploadIdPMetadata

> UploadIdPMetadata(ctx).IdpFile(idpFile).Execute()

Upload IdP metadata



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
	idpFile := os.NewFile(1234, "some_file") // *os.File | The IdP metadata XML file (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OrganizationsAPI.UploadIdPMetadata(context.Background()).IdpFile(idpFile).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationsAPI.UploadIdPMetadata``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUploadIdPMetadataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **idpFile** | ***os.File** | The IdP metadata XML file | 

### Return type

 (empty response body)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

