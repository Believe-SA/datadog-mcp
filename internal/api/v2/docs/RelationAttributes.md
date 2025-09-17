# RelationAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to [**RelationEntity**](RelationEntity.md) |  | [optional] 
**To** | Pointer to [**RelationEntity**](RelationEntity.md) |  | [optional] 
**Type** | Pointer to [**RelationType**](RelationType.md) |  | [optional] 

## Methods

### NewRelationAttributes

`func NewRelationAttributes() *RelationAttributes`

NewRelationAttributes instantiates a new RelationAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationAttributesWithDefaults

`func NewRelationAttributesWithDefaults() *RelationAttributes`

NewRelationAttributesWithDefaults instantiates a new RelationAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *RelationAttributes) GetFrom() RelationEntity`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *RelationAttributes) GetFromOk() (*RelationEntity, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *RelationAttributes) SetFrom(v RelationEntity)`

SetFrom sets From field to given value.

### HasFrom

`func (o *RelationAttributes) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *RelationAttributes) GetTo() RelationEntity`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *RelationAttributes) GetToOk() (*RelationEntity, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *RelationAttributes) SetTo(v RelationEntity)`

SetTo sets To field to given value.

### HasTo

`func (o *RelationAttributes) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetType

`func (o *RelationAttributes) GetType() RelationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationAttributes) GetTypeOk() (*RelationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationAttributes) SetType(v RelationType)`

SetType sets Type field to given value.

### HasType

`func (o *RelationAttributes) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


