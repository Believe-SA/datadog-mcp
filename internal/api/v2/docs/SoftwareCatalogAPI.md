# \SoftwareCatalogAPI

All URIs are relative to *https://api.datadoghq.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteCatalogEntity**](SoftwareCatalogAPI.md#DeleteCatalogEntity) | **Delete** /api/v2/catalog/entity/{entity_id} | Delete a single entity
[**DeleteCatalogKind**](SoftwareCatalogAPI.md#DeleteCatalogKind) | **Delete** /api/v2/catalog/kind/{kind_id} | Delete a single kind
[**ListCatalogEntity**](SoftwareCatalogAPI.md#ListCatalogEntity) | **Get** /api/v2/catalog/entity | Get a list of entities
[**ListCatalogKind**](SoftwareCatalogAPI.md#ListCatalogKind) | **Get** /api/v2/catalog/kind | Get a list of entity kinds
[**ListCatalogRelation**](SoftwareCatalogAPI.md#ListCatalogRelation) | **Get** /api/v2/catalog/relation | Get a list of entity relations
[**UpsertCatalogEntity**](SoftwareCatalogAPI.md#UpsertCatalogEntity) | **Post** /api/v2/catalog/entity | Create or update entities
[**UpsertCatalogKind**](SoftwareCatalogAPI.md#UpsertCatalogKind) | **Post** /api/v2/catalog/kind | Create or update kinds



## DeleteCatalogEntity

> DeleteCatalogEntity(ctx, entityId).Execute()

Delete a single entity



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
	entityId := "service:myservice" // string | UUID or Entity Ref.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SoftwareCatalogAPI.DeleteCatalogEntity(context.Background(), entityId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.DeleteCatalogEntity``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**entityId** | **string** | UUID or Entity Ref. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCatalogEntityRequest struct via the builder pattern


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


## DeleteCatalogKind

> DeleteCatalogKind(ctx, kindId).Execute()

Delete a single kind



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
	kindId := "my-job" // string | Entity kind.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SoftwareCatalogAPI.DeleteCatalogKind(context.Background(), kindId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.DeleteCatalogKind``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**kindId** | **string** | Entity kind. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCatalogKindRequest struct via the builder pattern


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


## ListCatalogEntity

> ListEntityCatalogResponse ListCatalogEntity(ctx).PageOffset(pageOffset).PageLimit(pageLimit).FilterId(filterId).FilterRef(filterRef).FilterName(filterName).FilterKind(filterKind).FilterOwner(filterOwner).FilterRelationType(filterRelationType).FilterExcludeSnapshot(filterExcludeSnapshot).Include(include).Execute()

Get a list of entities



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
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	pageLimit := int64(100) // int64 | Maximum number of entities in the response. (optional) (default to 100)
	filterId := "filterId_example" // string | Filter entities by UUID. (optional)
	filterRef := "service:shopping-cart" // string | Filter entities by reference (optional)
	filterName := "filterName_example" // string | Filter entities by name. (optional)
	filterKind := "filterKind_example" // string | Filter entities by kind. (optional)
	filterOwner := "filterOwner_example" // string | Filter entities by owner. (optional)
	filterRelationType := openapiclient.RelationType("RelationTypeOwns") // RelationType | Filter entities by relation type. (optional)
	filterExcludeSnapshot := "filterExcludeSnapshot_example" // string | Filter entities by excluding snapshotted entities. (optional)
	include := openapiclient.IncludeType("schema") // IncludeType | Include relationship data. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SoftwareCatalogAPI.ListCatalogEntity(context.Background()).PageOffset(pageOffset).PageLimit(pageLimit).FilterId(filterId).FilterRef(filterRef).FilterName(filterName).FilterKind(filterKind).FilterOwner(filterOwner).FilterRelationType(filterRelationType).FilterExcludeSnapshot(filterExcludeSnapshot).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.ListCatalogEntity``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCatalogEntity`: ListEntityCatalogResponse
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogAPI.ListCatalogEntity`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCatalogEntityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **pageLimit** | **int64** | Maximum number of entities in the response. | [default to 100]
 **filterId** | **string** | Filter entities by UUID. | 
 **filterRef** | **string** | Filter entities by reference | 
 **filterName** | **string** | Filter entities by name. | 
 **filterKind** | **string** | Filter entities by kind. | 
 **filterOwner** | **string** | Filter entities by owner. | 
 **filterRelationType** | [**RelationType**](RelationType.md) | Filter entities by relation type. | 
 **filterExcludeSnapshot** | **string** | Filter entities by excluding snapshotted entities. | 
 **include** | [**IncludeType**](IncludeType.md) | Include relationship data. | 

### Return type

[**ListEntityCatalogResponse**](ListEntityCatalogResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCatalogKind

> ListKindCatalogResponse ListCatalogKind(ctx).PageOffset(pageOffset).PageLimit(pageLimit).FilterId(filterId).FilterName(filterName).Execute()

Get a list of entity kinds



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
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	pageLimit := int64(100) // int64 | Maximum number of kinds in the response. (optional) (default to 100)
	filterId := "filterId_example" // string | Filter entities by UUID. (optional)
	filterName := "filterName_example" // string | Filter entities by name. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SoftwareCatalogAPI.ListCatalogKind(context.Background()).PageOffset(pageOffset).PageLimit(pageLimit).FilterId(filterId).FilterName(filterName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.ListCatalogKind``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCatalogKind`: ListKindCatalogResponse
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogAPI.ListCatalogKind`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCatalogKindRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **pageLimit** | **int64** | Maximum number of kinds in the response. | [default to 100]
 **filterId** | **string** | Filter entities by UUID. | 
 **filterName** | **string** | Filter entities by name. | 

### Return type

[**ListKindCatalogResponse**](ListKindCatalogResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCatalogRelation

> ListRelationCatalogResponse ListCatalogRelation(ctx).PageOffset(pageOffset).PageLimit(pageLimit).FilterType(filterType).FilterFromRef(filterFromRef).FilterToRef(filterToRef).Include(include).Execute()

Get a list of entity relations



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
	pageOffset := int64(0) // int64 | Specific offset to use as the beginning of the returned page. (optional) (default to 0)
	pageLimit := int64(100) // int64 | Maximum number of relations in the response. (optional) (default to 100)
	filterType := openapiclient.RelationType("RelationTypeOwns") // RelationType | Filter relations by type. (optional)
	filterFromRef := "service:shopping-cart" // string | Filter relations by the reference of the first entity in the relation. (optional)
	filterToRef := "service:shopping-cart" // string | Filter relations by the reference of the second entity in the relation. (optional)
	include := openapiclient.RelationIncludeType("entity") // RelationIncludeType | Include relationship data. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SoftwareCatalogAPI.ListCatalogRelation(context.Background()).PageOffset(pageOffset).PageLimit(pageLimit).FilterType(filterType).FilterFromRef(filterFromRef).FilterToRef(filterToRef).Include(include).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.ListCatalogRelation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCatalogRelation`: ListRelationCatalogResponse
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogAPI.ListCatalogRelation`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCatalogRelationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageOffset** | **int64** | Specific offset to use as the beginning of the returned page. | [default to 0]
 **pageLimit** | **int64** | Maximum number of relations in the response. | [default to 100]
 **filterType** | [**RelationType**](RelationType.md) | Filter relations by type. | 
 **filterFromRef** | **string** | Filter relations by the reference of the first entity in the relation. | 
 **filterToRef** | **string** | Filter relations by the reference of the second entity in the relation. | 
 **include** | [**RelationIncludeType**](RelationIncludeType.md) | Include relationship data. | 

### Return type

[**ListRelationCatalogResponse**](ListRelationCatalogResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertCatalogEntity

> UpsertCatalogEntityResponse UpsertCatalogEntity(ctx).Body(body).Execute()

Create or update entities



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
	body := openapiclient.UpsertCatalogEntityRequest{EntityV3: openapiclient.EntityV3{EntityV3API: openapiclient.NewEntityV3API(openapiclient.EntityV3APIVersion("v3"), openapiclient.EntityV3APIKind("api"), *openapiclient.NewEntityV3Metadata("myService"))}} // UpsertCatalogEntityRequest | Entity YAML or JSON.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SoftwareCatalogAPI.UpsertCatalogEntity(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.UpsertCatalogEntity``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertCatalogEntity`: UpsertCatalogEntityResponse
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogAPI.UpsertCatalogEntity`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertCatalogEntityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**UpsertCatalogEntityRequest**](UpsertCatalogEntityRequest.md) | Entity YAML or JSON. | 

### Return type

[**UpsertCatalogEntityResponse**](UpsertCatalogEntityResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpsertCatalogKind

> UpsertCatalogKindResponse UpsertCatalogKind(ctx).Body(body).Execute()

Create or update kinds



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
	body := openapiclient.UpsertCatalogKindRequest{KindObj: openapiclient.NewKindObj("my-job")} // UpsertCatalogKindRequest | Kind YAML or JSON.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SoftwareCatalogAPI.UpsertCatalogKind(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SoftwareCatalogAPI.UpsertCatalogKind``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpsertCatalogKind`: UpsertCatalogKindResponse
	fmt.Fprintf(os.Stdout, "Response from `SoftwareCatalogAPI.UpsertCatalogKind`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpsertCatalogKindRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**UpsertCatalogKindRequest**](UpsertCatalogKindRequest.md) | Kind YAML or JSON. | 

### Return type

[**UpsertCatalogKindResponse**](UpsertCatalogKindResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth), [AuthZ](../README.md#AuthZ), [appKeyAuth](../README.md#appKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

