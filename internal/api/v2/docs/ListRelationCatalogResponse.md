# ListRelationCatalogResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]RelationResponse**](RelationResponse.md) | Array of relation responses | [optional] 
**Included** | Pointer to [**[]EntityData**](EntityData.md) | List relation response included entities. | [optional] 
**Links** | Pointer to [**ListRelationCatalogResponseLinks**](ListRelationCatalogResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**RelationResponseMeta**](RelationResponseMeta.md) |  | [optional] 

## Methods

### NewListRelationCatalogResponse

`func NewListRelationCatalogResponse() *ListRelationCatalogResponse`

NewListRelationCatalogResponse instantiates a new ListRelationCatalogResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListRelationCatalogResponseWithDefaults

`func NewListRelationCatalogResponseWithDefaults() *ListRelationCatalogResponse`

NewListRelationCatalogResponseWithDefaults instantiates a new ListRelationCatalogResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListRelationCatalogResponse) GetData() []RelationResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListRelationCatalogResponse) GetDataOk() (*[]RelationResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListRelationCatalogResponse) SetData(v []RelationResponse)`

SetData sets Data field to given value.

### HasData

`func (o *ListRelationCatalogResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *ListRelationCatalogResponse) GetIncluded() []EntityData`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ListRelationCatalogResponse) GetIncludedOk() (*[]EntityData, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ListRelationCatalogResponse) SetIncluded(v []EntityData)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ListRelationCatalogResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *ListRelationCatalogResponse) GetLinks() ListRelationCatalogResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListRelationCatalogResponse) GetLinksOk() (*ListRelationCatalogResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListRelationCatalogResponse) SetLinks(v ListRelationCatalogResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListRelationCatalogResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListRelationCatalogResponse) GetMeta() RelationResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListRelationCatalogResponse) GetMetaOk() (*RelationResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListRelationCatalogResponse) SetMeta(v RelationResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListRelationCatalogResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


