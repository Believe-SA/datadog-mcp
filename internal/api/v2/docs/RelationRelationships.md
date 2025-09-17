# RelationRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FromEntity** | Pointer to [**RelationToEntity**](RelationToEntity.md) |  | [optional] 
**ToEntity** | Pointer to [**RelationToEntity**](RelationToEntity.md) |  | [optional] 

## Methods

### NewRelationRelationships

`func NewRelationRelationships() *RelationRelationships`

NewRelationRelationships instantiates a new RelationRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationRelationshipsWithDefaults

`func NewRelationRelationshipsWithDefaults() *RelationRelationships`

NewRelationRelationshipsWithDefaults instantiates a new RelationRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFromEntity

`func (o *RelationRelationships) GetFromEntity() RelationToEntity`

GetFromEntity returns the FromEntity field if non-nil, zero value otherwise.

### GetFromEntityOk

`func (o *RelationRelationships) GetFromEntityOk() (*RelationToEntity, bool)`

GetFromEntityOk returns a tuple with the FromEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromEntity

`func (o *RelationRelationships) SetFromEntity(v RelationToEntity)`

SetFromEntity sets FromEntity field to given value.

### HasFromEntity

`func (o *RelationRelationships) HasFromEntity() bool`

HasFromEntity returns a boolean if a field has been set.

### GetToEntity

`func (o *RelationRelationships) GetToEntity() RelationToEntity`

GetToEntity returns the ToEntity field if non-nil, zero value otherwise.

### GetToEntityOk

`func (o *RelationRelationships) GetToEntityOk() (*RelationToEntity, bool)`

GetToEntityOk returns a tuple with the ToEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToEntity

`func (o *RelationRelationships) SetToEntity(v RelationToEntity)`

SetToEntity sets ToEntity field to given value.

### HasToEntity

`func (o *RelationRelationships) HasToEntity() bool`

HasToEntity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


