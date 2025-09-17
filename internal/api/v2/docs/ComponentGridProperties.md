# ComponentGridProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackgroundColor** | Pointer to **string** | The background color of the grid. | [optional] [default to "default"]
**Children** | Pointer to [**[]Component**](Component.md) | The child components of the grid. | [optional] 
**IsVisible** | Pointer to [**ComponentGridPropertiesIsVisible**](ComponentGridPropertiesIsVisible.md) |  | [optional] 

## Methods

### NewComponentGridProperties

`func NewComponentGridProperties() *ComponentGridProperties`

NewComponentGridProperties instantiates a new ComponentGridProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComponentGridPropertiesWithDefaults

`func NewComponentGridPropertiesWithDefaults() *ComponentGridProperties`

NewComponentGridPropertiesWithDefaults instantiates a new ComponentGridProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackgroundColor

`func (o *ComponentGridProperties) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *ComponentGridProperties) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *ComponentGridProperties) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *ComponentGridProperties) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### GetChildren

`func (o *ComponentGridProperties) GetChildren() []Component`

GetChildren returns the Children field if non-nil, zero value otherwise.

### GetChildrenOk

`func (o *ComponentGridProperties) GetChildrenOk() (*[]Component, bool)`

GetChildrenOk returns a tuple with the Children field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildren

`func (o *ComponentGridProperties) SetChildren(v []Component)`

SetChildren sets Children field to given value.

### HasChildren

`func (o *ComponentGridProperties) HasChildren() bool`

HasChildren returns a boolean if a field has been set.

### GetIsVisible

`func (o *ComponentGridProperties) GetIsVisible() ComponentGridPropertiesIsVisible`

GetIsVisible returns the IsVisible field if non-nil, zero value otherwise.

### GetIsVisibleOk

`func (o *ComponentGridProperties) GetIsVisibleOk() (*ComponentGridPropertiesIsVisible, bool)`

GetIsVisibleOk returns a tuple with the IsVisible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsVisible

`func (o *ComponentGridProperties) SetIsVisible(v ComponentGridPropertiesIsVisible)`

SetIsVisible sets IsVisible field to given value.

### HasIsVisible

`func (o *ComponentGridProperties) HasIsVisible() bool`

HasIsVisible returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


