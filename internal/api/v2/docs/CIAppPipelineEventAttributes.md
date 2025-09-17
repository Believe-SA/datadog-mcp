# CIAppPipelineEventAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to **map[string]interface{}** | JSON object of attributes from CI Visibility pipeline events. | [optional] 
**CiLevel** | Pointer to [**CIAppPipelineLevel**](CIAppPipelineLevel.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Array of tags associated with your event. | [optional] 

## Methods

### NewCIAppPipelineEventAttributes

`func NewCIAppPipelineEventAttributes() *CIAppPipelineEventAttributes`

NewCIAppPipelineEventAttributes instantiates a new CIAppPipelineEventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventAttributesWithDefaults

`func NewCIAppPipelineEventAttributesWithDefaults() *CIAppPipelineEventAttributes`

NewCIAppPipelineEventAttributesWithDefaults instantiates a new CIAppPipelineEventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CIAppPipelineEventAttributes) GetAttributes() map[string]interface{}`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CIAppPipelineEventAttributes) GetAttributesOk() (*map[string]interface{}, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CIAppPipelineEventAttributes) SetAttributes(v map[string]interface{})`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CIAppPipelineEventAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetCiLevel

`func (o *CIAppPipelineEventAttributes) GetCiLevel() CIAppPipelineLevel`

GetCiLevel returns the CiLevel field if non-nil, zero value otherwise.

### GetCiLevelOk

`func (o *CIAppPipelineEventAttributes) GetCiLevelOk() (*CIAppPipelineLevel, bool)`

GetCiLevelOk returns a tuple with the CiLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCiLevel

`func (o *CIAppPipelineEventAttributes) SetCiLevel(v CIAppPipelineLevel)`

SetCiLevel sets CiLevel field to given value.

### HasCiLevel

`func (o *CIAppPipelineEventAttributes) HasCiLevel() bool`

HasCiLevel returns a boolean if a field has been set.

### GetTags

`func (o *CIAppPipelineEventAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


