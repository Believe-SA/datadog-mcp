# ContainerGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ContainerGroupAttributes**](ContainerGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Container Group ID. | [optional] 
**Relationships** | Pointer to [**ContainerGroupRelationships**](ContainerGroupRelationships.md) |  | [optional] 
**Type** | Pointer to [**ContainerGroupType**](ContainerGroupType.md) |  | [optional] [default to CONTAINER_GROUP]

## Methods

### NewContainerGroup

`func NewContainerGroup() *ContainerGroup`

NewContainerGroup instantiates a new ContainerGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerGroupWithDefaults

`func NewContainerGroupWithDefaults() *ContainerGroup`

NewContainerGroupWithDefaults instantiates a new ContainerGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ContainerGroup) GetAttributes() ContainerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ContainerGroup) GetAttributesOk() (*ContainerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ContainerGroup) SetAttributes(v ContainerGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ContainerGroup) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ContainerGroup) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ContainerGroup) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ContainerGroup) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ContainerGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *ContainerGroup) GetRelationships() ContainerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ContainerGroup) GetRelationshipsOk() (*ContainerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ContainerGroup) SetRelationships(v ContainerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ContainerGroup) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ContainerGroup) GetType() ContainerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerGroup) GetTypeOk() (*ContainerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerGroup) SetType(v ContainerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerGroup) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


