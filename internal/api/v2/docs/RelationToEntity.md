# RelationToEntity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**RelationshipItem**](RelationshipItem.md) |  | [optional] 
**Meta** | Pointer to [**EntityMeta**](EntityMeta.md) |  | [optional] 

## Methods

### NewRelationToEntity

`func NewRelationToEntity() *RelationToEntity`

NewRelationToEntity instantiates a new RelationToEntity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationToEntityWithDefaults

`func NewRelationToEntityWithDefaults() *RelationToEntity`

NewRelationToEntityWithDefaults instantiates a new RelationToEntity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *RelationToEntity) GetData() RelationshipItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *RelationToEntity) GetDataOk() (*RelationshipItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *RelationToEntity) SetData(v RelationshipItem)`

SetData sets Data field to given value.

### HasData

`func (o *RelationToEntity) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *RelationToEntity) GetMeta() EntityMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *RelationToEntity) GetMetaOk() (*EntityMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *RelationToEntity) SetMeta(v EntityMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *RelationToEntity) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


