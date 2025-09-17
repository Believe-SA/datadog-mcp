# ListEntityCatalogResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]EntityData**](EntityData.md) | List of entity data. | [optional] 
**Included** | Pointer to [**[]ListEntityCatalogResponseIncludedItem**](ListEntityCatalogResponseIncludedItem.md) | List entity response included. | [optional] 
**Links** | Pointer to [**ListEntityCatalogResponseLinks**](ListEntityCatalogResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**EntityResponseMeta**](EntityResponseMeta.md) |  | [optional] 

## Methods

### NewListEntityCatalogResponse

`func NewListEntityCatalogResponse() *ListEntityCatalogResponse`

NewListEntityCatalogResponse instantiates a new ListEntityCatalogResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListEntityCatalogResponseWithDefaults

`func NewListEntityCatalogResponseWithDefaults() *ListEntityCatalogResponse`

NewListEntityCatalogResponseWithDefaults instantiates a new ListEntityCatalogResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListEntityCatalogResponse) GetData() []EntityData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListEntityCatalogResponse) GetDataOk() (*[]EntityData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListEntityCatalogResponse) SetData(v []EntityData)`

SetData sets Data field to given value.

### HasData

`func (o *ListEntityCatalogResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *ListEntityCatalogResponse) GetIncluded() []ListEntityCatalogResponseIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ListEntityCatalogResponse) GetIncludedOk() (*[]ListEntityCatalogResponseIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ListEntityCatalogResponse) SetIncluded(v []ListEntityCatalogResponseIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ListEntityCatalogResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *ListEntityCatalogResponse) GetLinks() ListEntityCatalogResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListEntityCatalogResponse) GetLinksOk() (*ListEntityCatalogResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListEntityCatalogResponse) SetLinks(v ListEntityCatalogResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListEntityCatalogResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *ListEntityCatalogResponse) GetMeta() EntityResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListEntityCatalogResponse) GetMetaOk() (*EntityResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListEntityCatalogResponse) SetMeta(v EntityResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListEntityCatalogResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


