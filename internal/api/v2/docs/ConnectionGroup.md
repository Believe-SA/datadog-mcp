# ConnectionGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConnectionGroupId** | **string** | The &#x60;ConnectionGroup&#x60; &#x60;connectionGroupId&#x60;. | 
**Label** | **string** | The &#x60;ConnectionGroup&#x60; &#x60;label&#x60;. | 
**Tags** | **[]string** | The &#x60;ConnectionGroup&#x60; &#x60;tags&#x60;. | 

## Methods

### NewConnectionGroup

`func NewConnectionGroup(connectionGroupId string, label string, tags []string, ) *ConnectionGroup`

NewConnectionGroup instantiates a new ConnectionGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectionGroupWithDefaults

`func NewConnectionGroupWithDefaults() *ConnectionGroup`

NewConnectionGroupWithDefaults instantiates a new ConnectionGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConnectionGroupId

`func (o *ConnectionGroup) GetConnectionGroupId() string`

GetConnectionGroupId returns the ConnectionGroupId field if non-nil, zero value otherwise.

### GetConnectionGroupIdOk

`func (o *ConnectionGroup) GetConnectionGroupIdOk() (*string, bool)`

GetConnectionGroupIdOk returns a tuple with the ConnectionGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionGroupId

`func (o *ConnectionGroup) SetConnectionGroupId(v string)`

SetConnectionGroupId sets ConnectionGroupId field to given value.


### GetLabel

`func (o *ConnectionGroup) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *ConnectionGroup) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *ConnectionGroup) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetTags

`func (o *ConnectionGroup) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConnectionGroup) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConnectionGroup) SetTags(v []string)`

SetTags sets Tags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


