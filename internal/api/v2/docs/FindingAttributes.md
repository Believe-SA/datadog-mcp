# FindingAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DatadogLink** | Pointer to **string** | The Datadog relative link for this finding. | [optional] 
**Description** | Pointer to **string** | The description and remediation steps for this finding. | [optional] 
**Evaluation** | Pointer to [**FindingEvaluation**](FindingEvaluation.md) |  | [optional] 
**EvaluationChangedAt** | Pointer to **int64** | The date on which the evaluation for this finding changed (Unix ms). | [optional] 
**ExternalId** | Pointer to **string** | The cloud-based ID for the resource related to the finding. | [optional] 
**Mute** | Pointer to [**FindingMute**](FindingMute.md) |  | [optional] 
**Resource** | Pointer to **string** | The resource name of this finding. | [optional] 
**ResourceDiscoveryDate** | Pointer to **int64** | The date on which the resource was discovered (Unix ms). | [optional] 
**ResourceType** | Pointer to **string** | The resource type of this finding. | [optional] 
**Rule** | Pointer to [**FindingRule**](FindingRule.md) |  | [optional] 
**Status** | Pointer to [**FindingStatus**](FindingStatus.md) |  | [optional] 
**Tags** | Pointer to **[]string** | The tags associated with this finding. | [optional] 
**VulnerabilityType** | Pointer to [**FindingVulnerabilityType**](FindingVulnerabilityType.md) |  | [optional] 

## Methods

### NewFindingAttributes

`func NewFindingAttributes() *FindingAttributes`

NewFindingAttributes instantiates a new FindingAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFindingAttributesWithDefaults

`func NewFindingAttributesWithDefaults() *FindingAttributes`

NewFindingAttributesWithDefaults instantiates a new FindingAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatadogLink

`func (o *FindingAttributes) GetDatadogLink() string`

GetDatadogLink returns the DatadogLink field if non-nil, zero value otherwise.

### GetDatadogLinkOk

`func (o *FindingAttributes) GetDatadogLinkOk() (*string, bool)`

GetDatadogLinkOk returns a tuple with the DatadogLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadogLink

`func (o *FindingAttributes) SetDatadogLink(v string)`

SetDatadogLink sets DatadogLink field to given value.

### HasDatadogLink

`func (o *FindingAttributes) HasDatadogLink() bool`

HasDatadogLink returns a boolean if a field has been set.

### GetDescription

`func (o *FindingAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *FindingAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *FindingAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *FindingAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEvaluation

`func (o *FindingAttributes) GetEvaluation() FindingEvaluation`

GetEvaluation returns the Evaluation field if non-nil, zero value otherwise.

### GetEvaluationOk

`func (o *FindingAttributes) GetEvaluationOk() (*FindingEvaluation, bool)`

GetEvaluationOk returns a tuple with the Evaluation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluation

`func (o *FindingAttributes) SetEvaluation(v FindingEvaluation)`

SetEvaluation sets Evaluation field to given value.

### HasEvaluation

`func (o *FindingAttributes) HasEvaluation() bool`

HasEvaluation returns a boolean if a field has been set.

### GetEvaluationChangedAt

`func (o *FindingAttributes) GetEvaluationChangedAt() int64`

GetEvaluationChangedAt returns the EvaluationChangedAt field if non-nil, zero value otherwise.

### GetEvaluationChangedAtOk

`func (o *FindingAttributes) GetEvaluationChangedAtOk() (*int64, bool)`

GetEvaluationChangedAtOk returns a tuple with the EvaluationChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluationChangedAt

`func (o *FindingAttributes) SetEvaluationChangedAt(v int64)`

SetEvaluationChangedAt sets EvaluationChangedAt field to given value.

### HasEvaluationChangedAt

`func (o *FindingAttributes) HasEvaluationChangedAt() bool`

HasEvaluationChangedAt returns a boolean if a field has been set.

### GetExternalId

`func (o *FindingAttributes) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *FindingAttributes) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *FindingAttributes) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *FindingAttributes) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetMute

`func (o *FindingAttributes) GetMute() FindingMute`

GetMute returns the Mute field if non-nil, zero value otherwise.

### GetMuteOk

`func (o *FindingAttributes) GetMuteOk() (*FindingMute, bool)`

GetMuteOk returns a tuple with the Mute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMute

`func (o *FindingAttributes) SetMute(v FindingMute)`

SetMute sets Mute field to given value.

### HasMute

`func (o *FindingAttributes) HasMute() bool`

HasMute returns a boolean if a field has been set.

### GetResource

`func (o *FindingAttributes) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *FindingAttributes) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *FindingAttributes) SetResource(v string)`

SetResource sets Resource field to given value.

### HasResource

`func (o *FindingAttributes) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetResourceDiscoveryDate

`func (o *FindingAttributes) GetResourceDiscoveryDate() int64`

GetResourceDiscoveryDate returns the ResourceDiscoveryDate field if non-nil, zero value otherwise.

### GetResourceDiscoveryDateOk

`func (o *FindingAttributes) GetResourceDiscoveryDateOk() (*int64, bool)`

GetResourceDiscoveryDateOk returns a tuple with the ResourceDiscoveryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceDiscoveryDate

`func (o *FindingAttributes) SetResourceDiscoveryDate(v int64)`

SetResourceDiscoveryDate sets ResourceDiscoveryDate field to given value.

### HasResourceDiscoveryDate

`func (o *FindingAttributes) HasResourceDiscoveryDate() bool`

HasResourceDiscoveryDate returns a boolean if a field has been set.

### GetResourceType

`func (o *FindingAttributes) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *FindingAttributes) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *FindingAttributes) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.

### HasResourceType

`func (o *FindingAttributes) HasResourceType() bool`

HasResourceType returns a boolean if a field has been set.

### GetRule

`func (o *FindingAttributes) GetRule() FindingRule`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *FindingAttributes) GetRuleOk() (*FindingRule, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *FindingAttributes) SetRule(v FindingRule)`

SetRule sets Rule field to given value.

### HasRule

`func (o *FindingAttributes) HasRule() bool`

HasRule returns a boolean if a field has been set.

### GetStatus

`func (o *FindingAttributes) GetStatus() FindingStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *FindingAttributes) GetStatusOk() (*FindingStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *FindingAttributes) SetStatus(v FindingStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *FindingAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTags

`func (o *FindingAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *FindingAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *FindingAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *FindingAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetVulnerabilityType

`func (o *FindingAttributes) GetVulnerabilityType() FindingVulnerabilityType`

GetVulnerabilityType returns the VulnerabilityType field if non-nil, zero value otherwise.

### GetVulnerabilityTypeOk

`func (o *FindingAttributes) GetVulnerabilityTypeOk() (*FindingVulnerabilityType, bool)`

GetVulnerabilityTypeOk returns a tuple with the VulnerabilityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnerabilityType

`func (o *FindingAttributes) SetVulnerabilityType(v FindingVulnerabilityType)`

SetVulnerabilityType sets VulnerabilityType field to given value.

### HasVulnerabilityType

`func (o *FindingAttributes) HasVulnerabilityType() bool`

HasVulnerabilityType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


