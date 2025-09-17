# ContainerImage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ContainerImageAttributes**](ContainerImageAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Container Image ID. | [optional] 
**Type** | Pointer to [**ContainerImageType**](ContainerImageType.md) |  | [optional] [default to CONTAINER_IMAGE]

## Methods

### NewContainerImage

`func NewContainerImage() *ContainerImage`

NewContainerImage instantiates a new ContainerImage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageWithDefaults

`func NewContainerImageWithDefaults() *ContainerImage`

NewContainerImageWithDefaults instantiates a new ContainerImage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ContainerImage) GetAttributes() ContainerImageAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ContainerImage) GetAttributesOk() (*ContainerImageAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ContainerImage) SetAttributes(v ContainerImageAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ContainerImage) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ContainerImage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ContainerImage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ContainerImage) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ContainerImage) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ContainerImage) GetType() ContainerImageType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerImage) GetTypeOk() (*ContainerImageType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerImage) SetType(v ContainerImageType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerImage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


