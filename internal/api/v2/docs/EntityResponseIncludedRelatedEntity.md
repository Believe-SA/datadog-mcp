# EntityResponseIncludedRelatedEntity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityResponseIncludedRelatedEntityAttributes**](EntityResponseIncludedRelatedEntityAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Entity UUID. | [optional] 
**Meta** | Pointer to [**EntityResponseIncludedRelatedEntityMeta**](EntityResponseIncludedRelatedEntityMeta.md) |  | [optional] 
**Type** | Pointer to [**EntityResponseIncludedRelatedEntityType**](EntityResponseIncludedRelatedEntityType.md) |  | [optional] 

## Methods

### NewEntityResponseIncludedRelatedEntity

`func NewEntityResponseIncludedRelatedEntity() *EntityResponseIncludedRelatedEntity`

NewEntityResponseIncludedRelatedEntity instantiates a new EntityResponseIncludedRelatedEntity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedRelatedEntityWithDefaults

`func NewEntityResponseIncludedRelatedEntityWithDefaults() *EntityResponseIncludedRelatedEntity`

NewEntityResponseIncludedRelatedEntityWithDefaults instantiates a new EntityResponseIncludedRelatedEntity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EntityResponseIncludedRelatedEntity) GetAttributes() EntityResponseIncludedRelatedEntityAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EntityResponseIncludedRelatedEntity) GetAttributesOk() (*EntityResponseIncludedRelatedEntityAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EntityResponseIncludedRelatedEntity) SetAttributes(v EntityResponseIncludedRelatedEntityAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EntityResponseIncludedRelatedEntity) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EntityResponseIncludedRelatedEntity) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EntityResponseIncludedRelatedEntity) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EntityResponseIncludedRelatedEntity) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EntityResponseIncludedRelatedEntity) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMeta

`func (o *EntityResponseIncludedRelatedEntity) GetMeta() EntityResponseIncludedRelatedEntityMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *EntityResponseIncludedRelatedEntity) GetMetaOk() (*EntityResponseIncludedRelatedEntityMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *EntityResponseIncludedRelatedEntity) SetMeta(v EntityResponseIncludedRelatedEntityMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *EntityResponseIncludedRelatedEntity) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetType

`func (o *EntityResponseIncludedRelatedEntity) GetType() EntityResponseIncludedRelatedEntityType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityResponseIncludedRelatedEntity) GetTypeOk() (*EntityResponseIncludedRelatedEntityType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityResponseIncludedRelatedEntity) SetType(v EntityResponseIncludedRelatedEntityType)`

SetType sets Type field to given value.

### HasType

`func (o *EntityResponseIncludedRelatedEntity) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


