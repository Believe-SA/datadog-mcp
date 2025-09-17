# RelationEntity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | Pointer to **string** | Entity kind. | [optional] 
**Name** | Pointer to **string** | Entity name. | [optional] 
**Namespace** | Pointer to **string** | Entity namespace. | [optional] 

## Methods

### NewRelationEntity

`func NewRelationEntity() *RelationEntity`

NewRelationEntity instantiates a new RelationEntity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationEntityWithDefaults

`func NewRelationEntityWithDefaults() *RelationEntity`

NewRelationEntityWithDefaults instantiates a new RelationEntity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *RelationEntity) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *RelationEntity) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *RelationEntity) SetKind(v string)`

SetKind sets Kind field to given value.

### HasKind

`func (o *RelationEntity) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetName

`func (o *RelationEntity) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RelationEntity) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RelationEntity) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RelationEntity) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNamespace

`func (o *RelationEntity) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *RelationEntity) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *RelationEntity) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *RelationEntity) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


