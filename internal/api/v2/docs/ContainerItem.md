# ContainerItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ContainerGroupAttributes**](ContainerGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Container Group ID. | [optional] 
**Type** | Pointer to [**ContainerGroupType**](ContainerGroupType.md) |  | [optional] [default to CONTAINER_GROUP]
**Relationships** | Pointer to [**ContainerGroupRelationships**](ContainerGroupRelationships.md) |  | [optional] 

## Methods

### NewContainerItem

`func NewContainerItem() *ContainerItem`

NewContainerItem instantiates a new ContainerItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerItemWithDefaults

`func NewContainerItemWithDefaults() *ContainerItem`

NewContainerItemWithDefaults instantiates a new ContainerItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ContainerItem) GetAttributes() ContainerGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ContainerItem) GetAttributesOk() (*ContainerGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ContainerItem) SetAttributes(v ContainerGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ContainerItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ContainerItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ContainerItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ContainerItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ContainerItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ContainerItem) GetType() ContainerGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerItem) GetTypeOk() (*ContainerGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerItem) SetType(v ContainerGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerItem) HasType() bool`

HasType returns a boolean if a field has been set.

### GetRelationships

`func (o *ContainerItem) GetRelationships() ContainerGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ContainerItem) GetRelationshipsOk() (*ContainerGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ContainerItem) SetRelationships(v ContainerGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ContainerItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


