# MonitorUserTemplateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **NullableString** | A brief description of the monitor user template. | [optional] 
**MonitorDefinition** | **map[string]interface{}** | A valid monitor definition in the same format as the [V1 Monitor API](https://docs.datadoghq.com/api/latest/monitors/#create-a-monitor). | 
**Tags** | **[]string** | The definition of &#x60;MonitorUserTemplateTags&#x60; object. | 
**TemplateVariables** | Pointer to [**[]MonitorUserTemplateTemplateVariablesItems**](MonitorUserTemplateTemplateVariablesItems.md) | The definition of &#x60;MonitorUserTemplateTemplateVariables&#x60; object. | [optional] 
**Title** | **string** | The title of the monitor user template. | 

## Methods

### NewMonitorUserTemplateRequestAttributes

`func NewMonitorUserTemplateRequestAttributes(monitorDefinition map[string]interface{}, tags []string, title string, ) *MonitorUserTemplateRequestAttributes`

NewMonitorUserTemplateRequestAttributes instantiates a new MonitorUserTemplateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorUserTemplateRequestAttributesWithDefaults

`func NewMonitorUserTemplateRequestAttributesWithDefaults() *MonitorUserTemplateRequestAttributes`

NewMonitorUserTemplateRequestAttributesWithDefaults instantiates a new MonitorUserTemplateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *MonitorUserTemplateRequestAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MonitorUserTemplateRequestAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MonitorUserTemplateRequestAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MonitorUserTemplateRequestAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *MonitorUserTemplateRequestAttributes) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *MonitorUserTemplateRequestAttributes) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetMonitorDefinition

`func (o *MonitorUserTemplateRequestAttributes) GetMonitorDefinition() map[string]interface{}`

GetMonitorDefinition returns the MonitorDefinition field if non-nil, zero value otherwise.

### GetMonitorDefinitionOk

`func (o *MonitorUserTemplateRequestAttributes) GetMonitorDefinitionOk() (*map[string]interface{}, bool)`

GetMonitorDefinitionOk returns a tuple with the MonitorDefinition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorDefinition

`func (o *MonitorUserTemplateRequestAttributes) SetMonitorDefinition(v map[string]interface{})`

SetMonitorDefinition sets MonitorDefinition field to given value.


### GetTags

`func (o *MonitorUserTemplateRequestAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MonitorUserTemplateRequestAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MonitorUserTemplateRequestAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.


### GetTemplateVariables

`func (o *MonitorUserTemplateRequestAttributes) GetTemplateVariables() []MonitorUserTemplateTemplateVariablesItems`

GetTemplateVariables returns the TemplateVariables field if non-nil, zero value otherwise.

### GetTemplateVariablesOk

`func (o *MonitorUserTemplateRequestAttributes) GetTemplateVariablesOk() (*[]MonitorUserTemplateTemplateVariablesItems, bool)`

GetTemplateVariablesOk returns a tuple with the TemplateVariables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateVariables

`func (o *MonitorUserTemplateRequestAttributes) SetTemplateVariables(v []MonitorUserTemplateTemplateVariablesItems)`

SetTemplateVariables sets TemplateVariables field to given value.

### HasTemplateVariables

`func (o *MonitorUserTemplateRequestAttributes) HasTemplateVariables() bool`

HasTemplateVariables returns a boolean if a field has been set.

### GetTitle

`func (o *MonitorUserTemplateRequestAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MonitorUserTemplateRequestAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MonitorUserTemplateRequestAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


