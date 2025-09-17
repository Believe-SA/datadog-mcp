# Container

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ContainerAttributes**](ContainerAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Container ID. | [optional] 
**Type** | Pointer to [**ContainerType**](ContainerType.md) |  | [optional] [default to CONTAINER]

## Methods

### NewContainer

`func NewContainer() *Container`

NewContainer instantiates a new Container object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerWithDefaults

`func NewContainerWithDefaults() *Container`

NewContainerWithDefaults instantiates a new Container object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Container) GetAttributes() ContainerAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Container) GetAttributesOk() (*ContainerAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Container) SetAttributes(v ContainerAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Container) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Container) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Container) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Container) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Container) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *Container) GetType() ContainerType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Container) GetTypeOk() (*ContainerType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Container) SetType(v ContainerType)`

SetType sets Type field to given value.

### HasType

`func (o *Container) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


