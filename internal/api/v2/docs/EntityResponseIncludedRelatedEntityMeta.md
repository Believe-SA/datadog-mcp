# EntityResponseIncludedRelatedEntityMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Entity creation time. | [optional] 
**DefinedBy** | Pointer to **string** | Entity relation defined by. | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Entity modification time. | [optional] 
**Source** | Pointer to **string** | Entity relation source. | [optional] 

## Methods

### NewEntityResponseIncludedRelatedEntityMeta

`func NewEntityResponseIncludedRelatedEntityMeta() *EntityResponseIncludedRelatedEntityMeta`

NewEntityResponseIncludedRelatedEntityMeta instantiates a new EntityResponseIncludedRelatedEntityMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedRelatedEntityMetaWithDefaults

`func NewEntityResponseIncludedRelatedEntityMetaWithDefaults() *EntityResponseIncludedRelatedEntityMeta`

NewEntityResponseIncludedRelatedEntityMetaWithDefaults instantiates a new EntityResponseIncludedRelatedEntityMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *EntityResponseIncludedRelatedEntityMeta) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDefinedBy

`func (o *EntityResponseIncludedRelatedEntityMeta) GetDefinedBy() string`

GetDefinedBy returns the DefinedBy field if non-nil, zero value otherwise.

### GetDefinedByOk

`func (o *EntityResponseIncludedRelatedEntityMeta) GetDefinedByOk() (*string, bool)`

GetDefinedByOk returns a tuple with the DefinedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinedBy

`func (o *EntityResponseIncludedRelatedEntityMeta) SetDefinedBy(v string)`

SetDefinedBy sets DefinedBy field to given value.

### HasDefinedBy

`func (o *EntityResponseIncludedRelatedEntityMeta) HasDefinedBy() bool`

HasDefinedBy returns a boolean if a field has been set.

### GetModifiedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *EntityResponseIncludedRelatedEntityMeta) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *EntityResponseIncludedRelatedEntityMeta) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetSource

`func (o *EntityResponseIncludedRelatedEntityMeta) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *EntityResponseIncludedRelatedEntityMeta) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *EntityResponseIncludedRelatedEntityMeta) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *EntityResponseIncludedRelatedEntityMeta) HasSource() bool`

HasSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


