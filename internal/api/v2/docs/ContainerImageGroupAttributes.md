# ContainerImageGroupAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int64** | Number of Container Images in the group. | [optional] 
**Name** | Pointer to **string** | Name of the Container Image group. | [optional] 
**Tags** | Pointer to **map[string]interface{}** | Tags from the group name parsed in key/value format. | [optional] 

## Methods

### NewContainerImageGroupAttributes

`func NewContainerImageGroupAttributes() *ContainerImageGroupAttributes`

NewContainerImageGroupAttributes instantiates a new ContainerImageGroupAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageGroupAttributesWithDefaults

`func NewContainerImageGroupAttributesWithDefaults() *ContainerImageGroupAttributes`

NewContainerImageGroupAttributesWithDefaults instantiates a new ContainerImageGroupAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *ContainerImageGroupAttributes) GetCount() int64`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *ContainerImageGroupAttributes) GetCountOk() (*int64, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *ContainerImageGroupAttributes) SetCount(v int64)`

SetCount sets Count field to given value.

### HasCount

`func (o *ContainerImageGroupAttributes) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetName

`func (o *ContainerImageGroupAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ContainerImageGroupAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ContainerImageGroupAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ContainerImageGroupAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTags

`func (o *ContainerImageGroupAttributes) GetTags() map[string]interface{}`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ContainerImageGroupAttributes) GetTagsOk() (*map[string]interface{}, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ContainerImageGroupAttributes) SetTags(v map[string]interface{})`

SetTags sets Tags field to given value.

### HasTags

`func (o *ContainerImageGroupAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


