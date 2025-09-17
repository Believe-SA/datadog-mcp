# CloudWorkloadSecurityAgentPolicyAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BlockingRulesCount** | Pointer to **int32** | The number of rules with the blocking feature in this policy | [optional] 
**DatadogManaged** | Pointer to **bool** | Whether the policy is managed by Datadog | [optional] 
**Description** | Pointer to **string** | The description of the policy | [optional] 
**DisabledRulesCount** | Pointer to **int32** | The number of rules that are disabled in this policy | [optional] 
**Enabled** | Pointer to **bool** | Whether the Agent policy is enabled | [optional] 
**HostTags** | Pointer to **[]string** | The host tags defining where this policy is deployed | [optional] 
**HostTagsLists** | Pointer to **[][]string** | The host tags defining where this policy is deployed, the inner values are linked with AND, the outer values are linked with OR | [optional] 
**MonitoringRulesCount** | Pointer to **int32** | The number of rules in the monitoring state in this policy | [optional] 
**Name** | Pointer to **string** | The name of the policy | [optional] 
**PolicyVersion** | Pointer to **string** | The version of the policy | [optional] 
**Priority** | Pointer to **int64** | The priority of the policy | [optional] 
**RuleCount** | Pointer to **int32** | The number of rules in this policy | [optional] 
**UpdateDate** | Pointer to **int64** | Timestamp in milliseconds when the policy was last updated | [optional] 
**UpdatedAt** | Pointer to **int64** | When the policy was last updated, timestamp in milliseconds | [optional] 
**Updater** | Pointer to [**CloudWorkloadSecurityAgentPolicyUpdaterAttributes**](CloudWorkloadSecurityAgentPolicyUpdaterAttributes.md) |  | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentPolicyAttributes

`func NewCloudWorkloadSecurityAgentPolicyAttributes() *CloudWorkloadSecurityAgentPolicyAttributes`

NewCloudWorkloadSecurityAgentPolicyAttributes instantiates a new CloudWorkloadSecurityAgentPolicyAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyAttributesWithDefaults() *CloudWorkloadSecurityAgentPolicyAttributes`

NewCloudWorkloadSecurityAgentPolicyAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlockingRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetBlockingRulesCount() int32`

GetBlockingRulesCount returns the BlockingRulesCount field if non-nil, zero value otherwise.

### GetBlockingRulesCountOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetBlockingRulesCountOk() (*int32, bool)`

GetBlockingRulesCountOk returns a tuple with the BlockingRulesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockingRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetBlockingRulesCount(v int32)`

SetBlockingRulesCount sets BlockingRulesCount field to given value.

### HasBlockingRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasBlockingRulesCount() bool`

HasBlockingRulesCount returns a boolean if a field has been set.

### GetDatadogManaged

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDatadogManaged() bool`

GetDatadogManaged returns the DatadogManaged field if non-nil, zero value otherwise.

### GetDatadogManagedOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDatadogManagedOk() (*bool, bool)`

GetDatadogManagedOk returns a tuple with the DatadogManaged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadogManaged

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetDatadogManaged(v bool)`

SetDatadogManaged sets DatadogManaged field to given value.

### HasDatadogManaged

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasDatadogManaged() bool`

HasDatadogManaged returns a boolean if a field has been set.

### GetDescription

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisabledRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDisabledRulesCount() int32`

GetDisabledRulesCount returns the DisabledRulesCount field if non-nil, zero value otherwise.

### GetDisabledRulesCountOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetDisabledRulesCountOk() (*int32, bool)`

GetDisabledRulesCountOk returns a tuple with the DisabledRulesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetDisabledRulesCount(v int32)`

SetDisabledRulesCount sets DisabledRulesCount field to given value.

### HasDisabledRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasDisabledRulesCount() bool`

HasDisabledRulesCount returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetHostTags() []string`

GetHostTags returns the HostTags field if non-nil, zero value otherwise.

### GetHostTagsOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetHostTagsOk() (*[]string, bool)`

GetHostTagsOk returns a tuple with the HostTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetHostTags(v []string)`

SetHostTags sets HostTags field to given value.

### HasHostTags

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasHostTags() bool`

HasHostTags returns a boolean if a field has been set.

### GetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetHostTagsLists() [][]string`

GetHostTagsLists returns the HostTagsLists field if non-nil, zero value otherwise.

### GetHostTagsListsOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetHostTagsListsOk() (*[][]string, bool)`

GetHostTagsListsOk returns a tuple with the HostTagsLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetHostTagsLists(v [][]string)`

SetHostTagsLists sets HostTagsLists field to given value.

### HasHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasHostTagsLists() bool`

HasHostTagsLists returns a boolean if a field has been set.

### GetMonitoringRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetMonitoringRulesCount() int32`

GetMonitoringRulesCount returns the MonitoringRulesCount field if non-nil, zero value otherwise.

### GetMonitoringRulesCountOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetMonitoringRulesCountOk() (*int32, bool)`

GetMonitoringRulesCountOk returns a tuple with the MonitoringRulesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetMonitoringRulesCount(v int32)`

SetMonitoringRulesCount sets MonitoringRulesCount field to given value.

### HasMonitoringRulesCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasMonitoringRulesCount() bool`

HasMonitoringRulesCount returns a boolean if a field has been set.

### GetName

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPolicyVersion

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetPolicyVersion() string`

GetPolicyVersion returns the PolicyVersion field if non-nil, zero value otherwise.

### GetPolicyVersionOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetPolicyVersionOk() (*string, bool)`

GetPolicyVersionOk returns a tuple with the PolicyVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyVersion

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetPolicyVersion(v string)`

SetPolicyVersion sets PolicyVersion field to given value.

### HasPolicyVersion

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasPolicyVersion() bool`

HasPolicyVersion returns a boolean if a field has been set.

### GetPriority

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetPriority() int64`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetPriorityOk() (*int64, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetPriority(v int64)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetRuleCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetRuleCount() int32`

GetRuleCount returns the RuleCount field if non-nil, zero value otherwise.

### GetRuleCountOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetRuleCountOk() (*int32, bool)`

GetRuleCountOk returns a tuple with the RuleCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetRuleCount(v int32)`

SetRuleCount sets RuleCount field to given value.

### HasRuleCount

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasRuleCount() bool`

HasRuleCount returns a boolean if a field has been set.

### GetUpdateDate

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdateDate() int64`

GetUpdateDate returns the UpdateDate field if non-nil, zero value otherwise.

### GetUpdateDateOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdateDateOk() (*int64, bool)`

GetUpdateDateOk returns a tuple with the UpdateDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateDate

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetUpdateDate(v int64)`

SetUpdateDate sets UpdateDate field to given value.

### HasUpdateDate

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasUpdateDate() bool`

HasUpdateDate returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdater

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdater() CloudWorkloadSecurityAgentPolicyUpdaterAttributes`

GetUpdater returns the Updater field if non-nil, zero value otherwise.

### GetUpdaterOk

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) GetUpdaterOk() (*CloudWorkloadSecurityAgentPolicyUpdaterAttributes, bool)`

GetUpdaterOk returns a tuple with the Updater field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdater

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) SetUpdater(v CloudWorkloadSecurityAgentPolicyUpdaterAttributes)`

SetUpdater sets Updater field to given value.

### HasUpdater

`func (o *CloudWorkloadSecurityAgentPolicyAttributes) HasUpdater() bool`

HasUpdater returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


