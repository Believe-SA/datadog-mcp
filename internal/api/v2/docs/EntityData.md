# EntityData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityAttributes**](EntityAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Entity ID. | [optional] 
**Meta** | Pointer to [**EntityMeta**](EntityMeta.md) |  | [optional] 
**Relationships** | Pointer to [**EntityRelationships**](EntityRelationships.md) |  | [optional] 
**Type** | Pointer to **string** | Entity. | [optional] 

## Methods

### NewEntityData

`func NewEntityData() *EntityData`

NewEntityData instantiates a new EntityData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityDataWithDefaults

`func NewEntityDataWithDefaults() *EntityData`

NewEntityDataWithDefaults instantiates a new EntityData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EntityData) GetAttributes() EntityAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EntityData) GetAttributesOk() (*EntityAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EntityData) SetAttributes(v EntityAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EntityData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EntityData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EntityData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EntityData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EntityData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMeta

`func (o *EntityData) GetMeta() EntityMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *EntityData) GetMetaOk() (*EntityMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *EntityData) SetMeta(v EntityMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *EntityData) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetRelationships

`func (o *EntityData) GetRelationships() EntityRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *EntityData) GetRelationshipsOk() (*EntityRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *EntityData) SetRelationships(v EntityRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *EntityData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *EntityData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EntityData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


