# ComponentProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Children** | Pointer to [**[]Component**](Component.md) | The child components of the UI component. | [optional] 
**IsVisible** | Pointer to [**ComponentPropertiesIsVisible**](ComponentPropertiesIsVisible.md) |  | [optional] 

## Methods

### NewComponentProperties

`func NewComponentProperties() *ComponentProperties`

NewComponentProperties instantiates a new ComponentProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComponentPropertiesWithDefaults

`func NewComponentPropertiesWithDefaults() *ComponentProperties`

NewComponentPropertiesWithDefaults instantiates a new ComponentProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChildren

`func (o *ComponentProperties) GetChildren() []Component`

GetChildren returns the Children field if non-nil, zero value otherwise.

### GetChildrenOk

`func (o *ComponentProperties) GetChildrenOk() (*[]Component, bool)`

GetChildrenOk returns a tuple with the Children field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildren

`func (o *ComponentProperties) SetChildren(v []Component)`

SetChildren sets Children field to given value.

### HasChildren

`func (o *ComponentProperties) HasChildren() bool`

HasChildren returns a boolean if a field has been set.

### GetIsVisible

`func (o *ComponentProperties) GetIsVisible() ComponentPropertiesIsVisible`

GetIsVisible returns the IsVisible field if non-nil, zero value otherwise.

### GetIsVisibleOk

`func (o *ComponentProperties) GetIsVisibleOk() (*ComponentPropertiesIsVisible, bool)`

GetIsVisibleOk returns a tuple with the IsVisible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsVisible

`func (o *ComponentProperties) SetIsVisible(v ComponentPropertiesIsVisible)`

SetIsVisible sets IsVisible field to given value.

### HasIsVisible

`func (o *ComponentProperties) HasIsVisible() bool`

HasIsVisible returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


