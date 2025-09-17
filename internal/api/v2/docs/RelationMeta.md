# RelationMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Relation creation time. | [optional] 
**DefinedBy** | Pointer to **string** | Relation defined by. | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Relation modification time. | [optional] 
**Source** | Pointer to **string** | Relation source. | [optional] 

## Methods

### NewRelationMeta

`func NewRelationMeta() *RelationMeta`

NewRelationMeta instantiates a new RelationMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationMetaWithDefaults

`func NewRelationMetaWithDefaults() *RelationMeta`

NewRelationMetaWithDefaults instantiates a new RelationMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *RelationMeta) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RelationMeta) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RelationMeta) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RelationMeta) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDefinedBy

`func (o *RelationMeta) GetDefinedBy() string`

GetDefinedBy returns the DefinedBy field if non-nil, zero value otherwise.

### GetDefinedByOk

`func (o *RelationMeta) GetDefinedByOk() (*string, bool)`

GetDefinedByOk returns a tuple with the DefinedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinedBy

`func (o *RelationMeta) SetDefinedBy(v string)`

SetDefinedBy sets DefinedBy field to given value.

### HasDefinedBy

`func (o *RelationMeta) HasDefinedBy() bool`

HasDefinedBy returns a boolean if a field has been set.

### GetModifiedAt

`func (o *RelationMeta) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *RelationMeta) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *RelationMeta) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *RelationMeta) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetSource

`func (o *RelationMeta) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *RelationMeta) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *RelationMeta) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *RelationMeta) HasSource() bool`

HasSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


