# SimpleMonitorUserTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **time.Time** | The created timestamp of the template. | [optional] [readonly] 
**Description** | Pointer to **NullableString** | A brief description of the monitor user template. | [optional] 
**Id** | Pointer to **string** | The unique identifier. The initial version will match the template ID. | [optional] 
**MonitorDefinition** | Pointer to **map[string]interface{}** | A valid monitor definition in the same format as the [V1 Monitor API](https://docs.datadoghq.com/api/latest/monitors/#create-a-monitor). | [optional] 
**Tags** | Pointer to **[]string** | The definition of &#x60;MonitorUserTemplateTags&#x60; object. | [optional] 
**TemplateVariables** | Pointer to [**[]MonitorUserTemplateTemplateVariablesItems**](MonitorUserTemplateTemplateVariablesItems.md) | The definition of &#x60;MonitorUserTemplateTemplateVariables&#x60; object. | [optional] 
**Title** | Pointer to **string** | The title of the monitor user template. | [optional] 
**Version** | Pointer to **NullableInt64** | The version of the monitor user template. | [optional] [readonly] 

## Methods

### NewSimpleMonitorUserTemplate

`func NewSimpleMonitorUserTemplate() *SimpleMonitorUserTemplate`

NewSimpleMonitorUserTemplate instantiates a new SimpleMonitorUserTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSimpleMonitorUserTemplateWithDefaults

`func NewSimpleMonitorUserTemplateWithDefaults() *SimpleMonitorUserTemplate`

NewSimpleMonitorUserTemplateWithDefaults instantiates a new SimpleMonitorUserTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *SimpleMonitorUserTemplate) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *SimpleMonitorUserTemplate) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *SimpleMonitorUserTemplate) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *SimpleMonitorUserTemplate) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetDescription

`func (o *SimpleMonitorUserTemplate) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SimpleMonitorUserTemplate) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SimpleMonitorUserTemplate) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SimpleMonitorUserTemplate) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *SimpleMonitorUserTemplate) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *SimpleMonitorUserTemplate) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetId

`func (o *SimpleMonitorUserTemplate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SimpleMonitorUserTemplate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SimpleMonitorUserTemplate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SimpleMonitorUserTemplate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMonitorDefinition

`func (o *SimpleMonitorUserTemplate) GetMonitorDefinition() map[string]interface{}`

GetMonitorDefinition returns the MonitorDefinition field if non-nil, zero value otherwise.

### GetMonitorDefinitionOk

`func (o *SimpleMonitorUserTemplate) GetMonitorDefinitionOk() (*map[string]interface{}, bool)`

GetMonitorDefinitionOk returns a tuple with the MonitorDefinition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorDefinition

`func (o *SimpleMonitorUserTemplate) SetMonitorDefinition(v map[string]interface{})`

SetMonitorDefinition sets MonitorDefinition field to given value.

### HasMonitorDefinition

`func (o *SimpleMonitorUserTemplate) HasMonitorDefinition() bool`

HasMonitorDefinition returns a boolean if a field has been set.

### GetTags

`func (o *SimpleMonitorUserTemplate) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SimpleMonitorUserTemplate) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SimpleMonitorUserTemplate) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SimpleMonitorUserTemplate) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTemplateVariables

`func (o *SimpleMonitorUserTemplate) GetTemplateVariables() []MonitorUserTemplateTemplateVariablesItems`

GetTemplateVariables returns the TemplateVariables field if non-nil, zero value otherwise.

### GetTemplateVariablesOk

`func (o *SimpleMonitorUserTemplate) GetTemplateVariablesOk() (*[]MonitorUserTemplateTemplateVariablesItems, bool)`

GetTemplateVariablesOk returns a tuple with the TemplateVariables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateVariables

`func (o *SimpleMonitorUserTemplate) SetTemplateVariables(v []MonitorUserTemplateTemplateVariablesItems)`

SetTemplateVariables sets TemplateVariables field to given value.

### HasTemplateVariables

`func (o *SimpleMonitorUserTemplate) HasTemplateVariables() bool`

HasTemplateVariables returns a boolean if a field has been set.

### GetTitle

`func (o *SimpleMonitorUserTemplate) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SimpleMonitorUserTemplate) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SimpleMonitorUserTemplate) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *SimpleMonitorUserTemplate) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetVersion

`func (o *SimpleMonitorUserTemplate) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SimpleMonitorUserTemplate) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SimpleMonitorUserTemplate) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SimpleMonitorUserTemplate) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### SetVersionNil

`func (o *SimpleMonitorUserTemplate) SetVersionNil(b bool)`

 SetVersionNil sets the value for Version to be an explicit nil

### UnsetVersion
`func (o *SimpleMonitorUserTemplate) UnsetVersion()`

UnsetVersion ensures that no value is present for Version, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


