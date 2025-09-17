# ContainerAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContainerId** | Pointer to **string** | The ID of the container. | [optional] 
**CreatedAt** | Pointer to **string** | Time the container was created. | [optional] 
**Host** | Pointer to **string** | Hostname of the host running the container. | [optional] 
**ImageDigest** | Pointer to **NullableString** | Digest of the compressed image manifest. | [optional] 
**ImageName** | Pointer to **string** | Name of the associated container image. | [optional] 
**ImageTags** | Pointer to **[]string** | List of image tags associated with the container image. | [optional] 
**Name** | Pointer to **string** | Name of the container. | [optional] 
**StartedAt** | Pointer to **string** | Time the container was started. | [optional] 
**State** | Pointer to **string** | State of the container. This depends on the container runtime. | [optional] 
**Tags** | Pointer to **[]string** | List of tags associated with the container. | [optional] 

## Methods

### NewContainerAttributes

`func NewContainerAttributes() *ContainerAttributes`

NewContainerAttributes instantiates a new ContainerAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerAttributesWithDefaults

`func NewContainerAttributesWithDefaults() *ContainerAttributes`

NewContainerAttributesWithDefaults instantiates a new ContainerAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContainerId

`func (o *ContainerAttributes) GetContainerId() string`

GetContainerId returns the ContainerId field if non-nil, zero value otherwise.

### GetContainerIdOk

`func (o *ContainerAttributes) GetContainerIdOk() (*string, bool)`

GetContainerIdOk returns a tuple with the ContainerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerId

`func (o *ContainerAttributes) SetContainerId(v string)`

SetContainerId sets ContainerId field to given value.

### HasContainerId

`func (o *ContainerAttributes) HasContainerId() bool`

HasContainerId returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ContainerAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ContainerAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ContainerAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ContainerAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetHost

`func (o *ContainerAttributes) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *ContainerAttributes) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *ContainerAttributes) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *ContainerAttributes) HasHost() bool`

HasHost returns a boolean if a field has been set.

### GetImageDigest

`func (o *ContainerAttributes) GetImageDigest() string`

GetImageDigest returns the ImageDigest field if non-nil, zero value otherwise.

### GetImageDigestOk

`func (o *ContainerAttributes) GetImageDigestOk() (*string, bool)`

GetImageDigestOk returns a tuple with the ImageDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageDigest

`func (o *ContainerAttributes) SetImageDigest(v string)`

SetImageDigest sets ImageDigest field to given value.

### HasImageDigest

`func (o *ContainerAttributes) HasImageDigest() bool`

HasImageDigest returns a boolean if a field has been set.

### SetImageDigestNil

`func (o *ContainerAttributes) SetImageDigestNil(b bool)`

 SetImageDigestNil sets the value for ImageDigest to be an explicit nil

### UnsetImageDigest
`func (o *ContainerAttributes) UnsetImageDigest()`

UnsetImageDigest ensures that no value is present for ImageDigest, not even an explicit nil
### GetImageName

`func (o *ContainerAttributes) GetImageName() string`

GetImageName returns the ImageName field if non-nil, zero value otherwise.

### GetImageNameOk

`func (o *ContainerAttributes) GetImageNameOk() (*string, bool)`

GetImageNameOk returns a tuple with the ImageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageName

`func (o *ContainerAttributes) SetImageName(v string)`

SetImageName sets ImageName field to given value.

### HasImageName

`func (o *ContainerAttributes) HasImageName() bool`

HasImageName returns a boolean if a field has been set.

### GetImageTags

`func (o *ContainerAttributes) GetImageTags() []string`

GetImageTags returns the ImageTags field if non-nil, zero value otherwise.

### GetImageTagsOk

`func (o *ContainerAttributes) GetImageTagsOk() (*[]string, bool)`

GetImageTagsOk returns a tuple with the ImageTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageTags

`func (o *ContainerAttributes) SetImageTags(v []string)`

SetImageTags sets ImageTags field to given value.

### HasImageTags

`func (o *ContainerAttributes) HasImageTags() bool`

HasImageTags returns a boolean if a field has been set.

### SetImageTagsNil

`func (o *ContainerAttributes) SetImageTagsNil(b bool)`

 SetImageTagsNil sets the value for ImageTags to be an explicit nil

### UnsetImageTags
`func (o *ContainerAttributes) UnsetImageTags()`

UnsetImageTags ensures that no value is present for ImageTags, not even an explicit nil
### GetName

`func (o *ContainerAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ContainerAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ContainerAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ContainerAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStartedAt

`func (o *ContainerAttributes) GetStartedAt() string`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *ContainerAttributes) GetStartedAtOk() (*string, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *ContainerAttributes) SetStartedAt(v string)`

SetStartedAt sets StartedAt field to given value.

### HasStartedAt

`func (o *ContainerAttributes) HasStartedAt() bool`

HasStartedAt returns a boolean if a field has been set.

### GetState

`func (o *ContainerAttributes) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ContainerAttributes) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ContainerAttributes) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *ContainerAttributes) HasState() bool`

HasState returns a boolean if a field has been set.

### GetTags

`func (o *ContainerAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ContainerAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ContainerAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ContainerAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


