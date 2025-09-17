# MonitorUserTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **time.Time** | The created timestamp of the template. | [optional] [readonly] 
**Description** | Pointer to **NullableString** | A brief description of the monitor user template. | [optional] 
**Modified** | Pointer to **time.Time** | The last modified timestamp. When the template version was created. | [optional] [readonly] 
**MonitorDefinition** | Pointer to **map[string]interface{}** | A valid monitor definition in the same format as the [V1 Monitor API](https://docs.datadoghq.com/api/latest/monitors/#create-a-monitor). | [optional] 
**Tags** | Pointer to **[]string** | The definition of &#x60;MonitorUserTemplateTags&#x60; object. | [optional] 
**TemplateVariables** | Pointer to [**[]MonitorUserTemplateTemplateVariablesItems**](MonitorUserTemplateTemplateVariablesItems.md) | The definition of &#x60;MonitorUserTemplateTemplateVariables&#x60; object. | [optional] 
**Title** | Pointer to **string** | The title of the monitor user template. | [optional] 
**Version** | Pointer to **NullableInt64** | The version of the monitor user template. | [optional] [readonly] 
**Versions** | Pointer to [**[]SimpleMonitorUserTemplate**](SimpleMonitorUserTemplate.md) | All versions of the monitor user template. | [optional] 

## Methods

### NewMonitorUserTemplate

`func NewMonitorUserTemplate() *MonitorUserTemplate`

NewMonitorUserTemplate instantiates a new MonitorUserTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorUserTemplateWithDefaults

`func NewMonitorUserTemplateWithDefaults() *MonitorUserTemplate`

NewMonitorUserTemplateWithDefaults instantiates a new MonitorUserTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *MonitorUserTemplate) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *MonitorUserTemplate) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *MonitorUserTemplate) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *MonitorUserTemplate) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetDescription

`func (o *MonitorUserTemplate) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MonitorUserTemplate) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MonitorUserTemplate) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MonitorUserTemplate) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *MonitorUserTemplate) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *MonitorUserTemplate) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetModified

`func (o *MonitorUserTemplate) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *MonitorUserTemplate) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *MonitorUserTemplate) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *MonitorUserTemplate) HasModified() bool`

HasModified returns a boolean if a field has been set.

### GetMonitorDefinition

`func (o *MonitorUserTemplate) GetMonitorDefinition() map[string]interface{}`

GetMonitorDefinition returns the MonitorDefinition field if non-nil, zero value otherwise.

### GetMonitorDefinitionOk

`func (o *MonitorUserTemplate) GetMonitorDefinitionOk() (*map[string]interface{}, bool)`

GetMonitorDefinitionOk returns a tuple with the MonitorDefinition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorDefinition

`func (o *MonitorUserTemplate) SetMonitorDefinition(v map[string]interface{})`

SetMonitorDefinition sets MonitorDefinition field to given value.

### HasMonitorDefinition

`func (o *MonitorUserTemplate) HasMonitorDefinition() bool`

HasMonitorDefinition returns a boolean if a field has been set.

### GetTags

`func (o *MonitorUserTemplate) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MonitorUserTemplate) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MonitorUserTemplate) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MonitorUserTemplate) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTemplateVariables

`func (o *MonitorUserTemplate) GetTemplateVariables() []MonitorUserTemplateTemplateVariablesItems`

GetTemplateVariables returns the TemplateVariables field if non-nil, zero value otherwise.

### GetTemplateVariablesOk

`func (o *MonitorUserTemplate) GetTemplateVariablesOk() (*[]MonitorUserTemplateTemplateVariablesItems, bool)`

GetTemplateVariablesOk returns a tuple with the TemplateVariables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateVariables

`func (o *MonitorUserTemplate) SetTemplateVariables(v []MonitorUserTemplateTemplateVariablesItems)`

SetTemplateVariables sets TemplateVariables field to given value.

### HasTemplateVariables

`func (o *MonitorUserTemplate) HasTemplateVariables() bool`

HasTemplateVariables returns a boolean if a field has been set.

### GetTitle

`func (o *MonitorUserTemplate) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MonitorUserTemplate) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MonitorUserTemplate) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MonitorUserTemplate) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetVersion

`func (o *MonitorUserTemplate) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *MonitorUserTemplate) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *MonitorUserTemplate) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *MonitorUserTemplate) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### SetVersionNil

`func (o *MonitorUserTemplate) SetVersionNil(b bool)`

 SetVersionNil sets the value for Version to be an explicit nil

### UnsetVersion
`func (o *MonitorUserTemplate) UnsetVersion()`

UnsetVersion ensures that no value is present for Version, not even an explicit nil
### GetVersions

`func (o *MonitorUserTemplate) GetVersions() []SimpleMonitorUserTemplate`

GetVersions returns the Versions field if non-nil, zero value otherwise.

### GetVersionsOk

`func (o *MonitorUserTemplate) GetVersionsOk() (*[]SimpleMonitorUserTemplate, bool)`

GetVersionsOk returns a tuple with the Versions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersions

`func (o *MonitorUserTemplate) SetVersions(v []SimpleMonitorUserTemplate)`

SetVersions sets Versions field to given value.

### HasVersions

`func (o *MonitorUserTemplate) HasVersions() bool`

HasVersions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


