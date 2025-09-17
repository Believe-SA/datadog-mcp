# ListEntityCatalogResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityResponseIncludedRelatedIncidentAttributes**](EntityResponseIncludedRelatedIncidentAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Incident ID. | [optional] 
**Type** | Pointer to [**EntityResponseIncludedIncidentType**](EntityResponseIncludedIncidentType.md) |  | [optional] 
**Meta** | Pointer to [**EntityResponseIncludedRelatedEntityMeta**](EntityResponseIncludedRelatedEntityMeta.md) |  | [optional] 

## Methods

### NewListEntityCatalogResponseIncludedItem

`func NewListEntityCatalogResponseIncludedItem() *ListEntityCatalogResponseIncludedItem`

NewListEntityCatalogResponseIncludedItem instantiates a new ListEntityCatalogResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListEntityCatalogResponseIncludedItemWithDefaults

`func NewListEntityCatalogResponseIncludedItemWithDefaults() *ListEntityCatalogResponseIncludedItem`

NewListEntityCatalogResponseIncludedItemWithDefaults instantiates a new ListEntityCatalogResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ListEntityCatalogResponseIncludedItem) GetAttributes() EntityResponseIncludedRelatedIncidentAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ListEntityCatalogResponseIncludedItem) GetAttributesOk() (*EntityResponseIncludedRelatedIncidentAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ListEntityCatalogResponseIncludedItem) SetAttributes(v EntityResponseIncludedRelatedIncidentAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ListEntityCatalogResponseIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ListEntityCatalogResponseIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ListEntityCatalogResponseIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ListEntityCatalogResponseIncludedItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ListEntityCatalogResponseIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ListEntityCatalogResponseIncludedItem) GetType() EntityResponseIncludedIncidentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ListEntityCatalogResponseIncludedItem) GetTypeOk() (*EntityResponseIncludedIncidentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ListEntityCatalogResponseIncludedItem) SetType(v EntityResponseIncludedIncidentType)`

SetType sets Type field to given value.

### HasType

`func (o *ListEntityCatalogResponseIncludedItem) HasType() bool`

HasType returns a boolean if a field has been set.

### GetMeta

`func (o *ListEntityCatalogResponseIncludedItem) GetMeta() EntityResponseIncludedRelatedEntityMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListEntityCatalogResponseIncludedItem) GetMetaOk() (*EntityResponseIncludedRelatedEntityMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListEntityCatalogResponseIncludedItem) SetMeta(v EntityResponseIncludedRelatedEntityMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListEntityCatalogResponseIncludedItem) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


