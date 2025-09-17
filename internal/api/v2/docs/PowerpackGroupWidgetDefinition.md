# PowerpackGroupWidgetDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LayoutType** | **string** | Layout type of widgets. | 
**ShowTitle** | Pointer to **bool** | Boolean indicating whether powerpack group title should be visible or not. | [optional] 
**Title** | Pointer to **string** | Name for the group widget. | [optional] 
**Type** | **string** | Type of widget, must be group. | 
**Widgets** | [**[]PowerpackInnerWidgets**](PowerpackInnerWidgets.md) | Widgets inside the powerpack. | 

## Methods

### NewPowerpackGroupWidgetDefinition

`func NewPowerpackGroupWidgetDefinition(layoutType string, type_ string, widgets []PowerpackInnerWidgets, ) *PowerpackGroupWidgetDefinition`

NewPowerpackGroupWidgetDefinition instantiates a new PowerpackGroupWidgetDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpackGroupWidgetDefinitionWithDefaults

`func NewPowerpackGroupWidgetDefinitionWithDefaults() *PowerpackGroupWidgetDefinition`

NewPowerpackGroupWidgetDefinitionWithDefaults instantiates a new PowerpackGroupWidgetDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayoutType

`func (o *PowerpackGroupWidgetDefinition) GetLayoutType() string`

GetLayoutType returns the LayoutType field if non-nil, zero value otherwise.

### GetLayoutTypeOk

`func (o *PowerpackGroupWidgetDefinition) GetLayoutTypeOk() (*string, bool)`

GetLayoutTypeOk returns a tuple with the LayoutType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayoutType

`func (o *PowerpackGroupWidgetDefinition) SetLayoutType(v string)`

SetLayoutType sets LayoutType field to given value.


### GetShowTitle

`func (o *PowerpackGroupWidgetDefinition) GetShowTitle() bool`

GetShowTitle returns the ShowTitle field if non-nil, zero value otherwise.

### GetShowTitleOk

`func (o *PowerpackGroupWidgetDefinition) GetShowTitleOk() (*bool, bool)`

GetShowTitleOk returns a tuple with the ShowTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowTitle

`func (o *PowerpackGroupWidgetDefinition) SetShowTitle(v bool)`

SetShowTitle sets ShowTitle field to given value.

### HasShowTitle

`func (o *PowerpackGroupWidgetDefinition) HasShowTitle() bool`

HasShowTitle returns a boolean if a field has been set.

### GetTitle

`func (o *PowerpackGroupWidgetDefinition) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PowerpackGroupWidgetDefinition) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PowerpackGroupWidgetDefinition) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *PowerpackGroupWidgetDefinition) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *PowerpackGroupWidgetDefinition) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PowerpackGroupWidgetDefinition) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PowerpackGroupWidgetDefinition) SetType(v string)`

SetType sets Type field to given value.


### GetWidgets

`func (o *PowerpackGroupWidgetDefinition) GetWidgets() []PowerpackInnerWidgets`

GetWidgets returns the Widgets field if non-nil, zero value otherwise.

### GetWidgetsOk

`func (o *PowerpackGroupWidgetDefinition) GetWidgetsOk() (*[]PowerpackInnerWidgets, bool)`

GetWidgetsOk returns a tuple with the Widgets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgets

`func (o *PowerpackGroupWidgetDefinition) SetWidgets(v []PowerpackInnerWidgets)`

SetWidgets sets Widgets field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


