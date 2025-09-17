# PowerpackAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of this powerpack. | [optional] 
**GroupWidget** | [**PowerpackGroupWidget**](PowerpackGroupWidget.md) |  | 
**Name** | **string** | Name of the powerpack. | 
**Tags** | Pointer to **[]string** | List of tags to identify this powerpack. | [optional] 
**TemplateVariables** | Pointer to [**[]PowerpackTemplateVariable**](PowerpackTemplateVariable.md) | List of template variables for this powerpack. | [optional] 

## Methods

### NewPowerpackAttributes

`func NewPowerpackAttributes(groupWidget PowerpackGroupWidget, name string, ) *PowerpackAttributes`

NewPowerpackAttributes instantiates a new PowerpackAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpackAttributesWithDefaults

`func NewPowerpackAttributesWithDefaults() *PowerpackAttributes`

NewPowerpackAttributesWithDefaults instantiates a new PowerpackAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *PowerpackAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PowerpackAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PowerpackAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *PowerpackAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetGroupWidget

`func (o *PowerpackAttributes) GetGroupWidget() PowerpackGroupWidget`

GetGroupWidget returns the GroupWidget field if non-nil, zero value otherwise.

### GetGroupWidgetOk

`func (o *PowerpackAttributes) GetGroupWidgetOk() (*PowerpackGroupWidget, bool)`

GetGroupWidgetOk returns a tuple with the GroupWidget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupWidget

`func (o *PowerpackAttributes) SetGroupWidget(v PowerpackGroupWidget)`

SetGroupWidget sets GroupWidget field to given value.


### GetName

`func (o *PowerpackAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PowerpackAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PowerpackAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetTags

`func (o *PowerpackAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *PowerpackAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *PowerpackAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *PowerpackAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTemplateVariables

`func (o *PowerpackAttributes) GetTemplateVariables() []PowerpackTemplateVariable`

GetTemplateVariables returns the TemplateVariables field if non-nil, zero value otherwise.

### GetTemplateVariablesOk

`func (o *PowerpackAttributes) GetTemplateVariablesOk() (*[]PowerpackTemplateVariable, bool)`

GetTemplateVariablesOk returns a tuple with the TemplateVariables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateVariables

`func (o *PowerpackAttributes) SetTemplateVariables(v []PowerpackTemplateVariable)`

SetTemplateVariables sets TemplateVariables field to given value.

### HasTemplateVariables

`func (o *PowerpackAttributes) HasTemplateVariables() bool`

HasTemplateVariables returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


