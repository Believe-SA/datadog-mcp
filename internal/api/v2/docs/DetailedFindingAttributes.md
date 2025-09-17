# DetailedFindingAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Evaluation** | Pointer to [**FindingEvaluation**](FindingEvaluation.md) |  | [optional] 
**EvaluationChangedAt** | Pointer to **int64** | The date on which the evaluation for this finding changed (Unix ms). | [optional] 
**Message** | Pointer to **string** | The remediation message for this finding. | [optional] 
**Mute** | Pointer to [**FindingMute**](FindingMute.md) |  | [optional] 
**Resource** | Pointer to **string** | The resource name of this finding. | [optional] 
**ResourceConfiguration** | Pointer to **map[string]interface{}** | The resource configuration for this finding. | [optional] 
**ResourceDiscoveryDate** | Pointer to **int64** | The date on which the resource was discovered (Unix ms). | [optional] 
**ResourceType** | Pointer to **string** | The resource type of this finding. | [optional] 
**Rule** | Pointer to [**FindingRule**](FindingRule.md) |  | [optional] 
**Status** | Pointer to [**FindingStatus**](FindingStatus.md) |  | [optional] 
**Tags** | Pointer to **[]string** | The tags associated with this finding. | [optional] 

## Methods

### NewDetailedFindingAttributes

`func NewDetailedFindingAttributes() *DetailedFindingAttributes`

NewDetailedFindingAttributes instantiates a new DetailedFindingAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDetailedFindingAttributesWithDefaults

`func NewDetailedFindingAttributesWithDefaults() *DetailedFindingAttributes`

NewDetailedFindingAttributesWithDefaults instantiates a new DetailedFindingAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvaluation

`func (o *DetailedFindingAttributes) GetEvaluation() FindingEvaluation`

GetEvaluation returns the Evaluation field if non-nil, zero value otherwise.

### GetEvaluationOk

`func (o *DetailedFindingAttributes) GetEvaluationOk() (*FindingEvaluation, bool)`

GetEvaluationOk returns a tuple with the Evaluation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluation

`func (o *DetailedFindingAttributes) SetEvaluation(v FindingEvaluation)`

SetEvaluation sets Evaluation field to given value.

### HasEvaluation

`func (o *DetailedFindingAttributes) HasEvaluation() bool`

HasEvaluation returns a boolean if a field has been set.

### GetEvaluationChangedAt

`func (o *DetailedFindingAttributes) GetEvaluationChangedAt() int64`

GetEvaluationChangedAt returns the EvaluationChangedAt field if non-nil, zero value otherwise.

### GetEvaluationChangedAtOk

`func (o *DetailedFindingAttributes) GetEvaluationChangedAtOk() (*int64, bool)`

GetEvaluationChangedAtOk returns a tuple with the EvaluationChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluationChangedAt

`func (o *DetailedFindingAttributes) SetEvaluationChangedAt(v int64)`

SetEvaluationChangedAt sets EvaluationChangedAt field to given value.

### HasEvaluationChangedAt

`func (o *DetailedFindingAttributes) HasEvaluationChangedAt() bool`

HasEvaluationChangedAt returns a boolean if a field has been set.

### GetMessage

`func (o *DetailedFindingAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DetailedFindingAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DetailedFindingAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DetailedFindingAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetMute

`func (o *DetailedFindingAttributes) GetMute() FindingMute`

GetMute returns the Mute field if non-nil, zero value otherwise.

### GetMuteOk

`func (o *DetailedFindingAttributes) GetMuteOk() (*FindingMute, bool)`

GetMuteOk returns a tuple with the Mute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMute

`func (o *DetailedFindingAttributes) SetMute(v FindingMute)`

SetMute sets Mute field to given value.

### HasMute

`func (o *DetailedFindingAttributes) HasMute() bool`

HasMute returns a boolean if a field has been set.

### GetResource

`func (o *DetailedFindingAttributes) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *DetailedFindingAttributes) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *DetailedFindingAttributes) SetResource(v string)`

SetResource sets Resource field to given value.

### HasResource

`func (o *DetailedFindingAttributes) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetResourceConfiguration

`func (o *DetailedFindingAttributes) GetResourceConfiguration() map[string]interface{}`

GetResourceConfiguration returns the ResourceConfiguration field if non-nil, zero value otherwise.

### GetResourceConfigurationOk

`func (o *DetailedFindingAttributes) GetResourceConfigurationOk() (*map[string]interface{}, bool)`

GetResourceConfigurationOk returns a tuple with the ResourceConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceConfiguration

`func (o *DetailedFindingAttributes) SetResourceConfiguration(v map[string]interface{})`

SetResourceConfiguration sets ResourceConfiguration field to given value.

### HasResourceConfiguration

`func (o *DetailedFindingAttributes) HasResourceConfiguration() bool`

HasResourceConfiguration returns a boolean if a field has been set.

### GetResourceDiscoveryDate

`func (o *DetailedFindingAttributes) GetResourceDiscoveryDate() int64`

GetResourceDiscoveryDate returns the ResourceDiscoveryDate field if non-nil, zero value otherwise.

### GetResourceDiscoveryDateOk

`func (o *DetailedFindingAttributes) GetResourceDiscoveryDateOk() (*int64, bool)`

GetResourceDiscoveryDateOk returns a tuple with the ResourceDiscoveryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceDiscoveryDate

`func (o *DetailedFindingAttributes) SetResourceDiscoveryDate(v int64)`

SetResourceDiscoveryDate sets ResourceDiscoveryDate field to given value.

### HasResourceDiscoveryDate

`func (o *DetailedFindingAttributes) HasResourceDiscoveryDate() bool`

HasResourceDiscoveryDate returns a boolean if a field has been set.

### GetResourceType

`func (o *DetailedFindingAttributes) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *DetailedFindingAttributes) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *DetailedFindingAttributes) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.

### HasResourceType

`func (o *DetailedFindingAttributes) HasResourceType() bool`

HasResourceType returns a boolean if a field has been set.

### GetRule

`func (o *DetailedFindingAttributes) GetRule() FindingRule`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *DetailedFindingAttributes) GetRuleOk() (*FindingRule, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *DetailedFindingAttributes) SetRule(v FindingRule)`

SetRule sets Rule field to given value.

### HasRule

`func (o *DetailedFindingAttributes) HasRule() bool`

HasRule returns a boolean if a field has been set.

### GetStatus

`func (o *DetailedFindingAttributes) GetStatus() FindingStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DetailedFindingAttributes) GetStatusOk() (*FindingStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DetailedFindingAttributes) SetStatus(v FindingStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DetailedFindingAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTags

`func (o *DetailedFindingAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *DetailedFindingAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *DetailedFindingAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *DetailedFindingAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


