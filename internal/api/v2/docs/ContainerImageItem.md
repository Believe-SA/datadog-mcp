# ContainerImageItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ContainerImageGroupAttributes**](ContainerImageGroupAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Container Image Group ID. | [optional] 
**Type** | Pointer to [**ContainerImageGroupType**](ContainerImageGroupType.md) |  | [optional] [default to CONTAINER_IMAGE_GROUP]
**Relationships** | Pointer to [**ContainerImageGroupRelationships**](ContainerImageGroupRelationships.md) |  | [optional] 

## Methods

### NewContainerImageItem

`func NewContainerImageItem() *ContainerImageItem`

NewContainerImageItem instantiates a new ContainerImageItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageItemWithDefaults

`func NewContainerImageItemWithDefaults() *ContainerImageItem`

NewContainerImageItemWithDefaults instantiates a new ContainerImageItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ContainerImageItem) GetAttributes() ContainerImageGroupAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ContainerImageItem) GetAttributesOk() (*ContainerImageGroupAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ContainerImageItem) SetAttributes(v ContainerImageGroupAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ContainerImageItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ContainerImageItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ContainerImageItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ContainerImageItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ContainerImageItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ContainerImageItem) GetType() ContainerImageGroupType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerImageItem) GetTypeOk() (*ContainerImageGroupType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerImageItem) SetType(v ContainerImageGroupType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerImageItem) HasType() bool`

HasType returns a boolean if a field has been set.

### GetRelationships

`func (o *ContainerImageItem) GetRelationships() ContainerImageGroupRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ContainerImageItem) GetRelationshipsOk() (*ContainerImageGroupRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ContainerImageItem) SetRelationships(v ContainerImageGroupRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ContainerImageItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


