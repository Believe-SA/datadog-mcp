# RelationshipItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Associated data ID. | [optional] 
**Type** | Pointer to **string** | Relationship type. | [optional] 

## Methods

### NewRelationshipItem

`func NewRelationshipItem() *RelationshipItem`

NewRelationshipItem instantiates a new RelationshipItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipItemWithDefaults

`func NewRelationshipItemWithDefaults() *RelationshipItem`

NewRelationshipItemWithDefaults instantiates a new RelationshipItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RelationshipItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RelationshipItem) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipItem) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipItem) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *RelationshipItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


