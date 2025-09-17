# PatchNotificationRuleParametersDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Field used to enable or disable the rule. | [optional] 
**Name** | Pointer to **string** | Name of the notification rule. | [optional] 
**Selectors** | Pointer to [**Selectors**](Selectors.md) |  | [optional] 
**Targets** | Pointer to **[]string** | List of recipients to notify when a notification rule is triggered. Many different target types are supported, such as email addresses, Slack channels, and PagerDuty services. The appropriate integrations need to be properly configured to send notifications to the specified targets. | [optional] 
**TimeAggregation** | Pointer to **int64** | Time aggregation period (in seconds) is used to aggregate the results of the notification rule evaluation. Results are aggregated over a selected time frame using a rolling window, which updates with each new evaluation. Notifications are only sent for new issues discovered during the window. Time aggregation is only available for vulnerability-based notification rules. When omitted or set to 0, no aggregation is done. | [optional] 
**Version** | Pointer to **int64** | Version of the notification rule. It is updated when the rule is modified. | [optional] 

## Methods

### NewPatchNotificationRuleParametersDataAttributes

`func NewPatchNotificationRuleParametersDataAttributes() *PatchNotificationRuleParametersDataAttributes`

NewPatchNotificationRuleParametersDataAttributes instantiates a new PatchNotificationRuleParametersDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchNotificationRuleParametersDataAttributesWithDefaults

`func NewPatchNotificationRuleParametersDataAttributesWithDefaults() *PatchNotificationRuleParametersDataAttributes`

NewPatchNotificationRuleParametersDataAttributesWithDefaults instantiates a new PatchNotificationRuleParametersDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *PatchNotificationRuleParametersDataAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PatchNotificationRuleParametersDataAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *PatchNotificationRuleParametersDataAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetName

`func (o *PatchNotificationRuleParametersDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PatchNotificationRuleParametersDataAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PatchNotificationRuleParametersDataAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSelectors

`func (o *PatchNotificationRuleParametersDataAttributes) GetSelectors() Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetSelectorsOk() (*Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *PatchNotificationRuleParametersDataAttributes) SetSelectors(v Selectors)`

SetSelectors sets Selectors field to given value.

### HasSelectors

`func (o *PatchNotificationRuleParametersDataAttributes) HasSelectors() bool`

HasSelectors returns a boolean if a field has been set.

### GetTargets

`func (o *PatchNotificationRuleParametersDataAttributes) GetTargets() []string`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetTargetsOk() (*[]string, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *PatchNotificationRuleParametersDataAttributes) SetTargets(v []string)`

SetTargets sets Targets field to given value.

### HasTargets

`func (o *PatchNotificationRuleParametersDataAttributes) HasTargets() bool`

HasTargets returns a boolean if a field has been set.

### GetTimeAggregation

`func (o *PatchNotificationRuleParametersDataAttributes) GetTimeAggregation() int64`

GetTimeAggregation returns the TimeAggregation field if non-nil, zero value otherwise.

### GetTimeAggregationOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetTimeAggregationOk() (*int64, bool)`

GetTimeAggregationOk returns a tuple with the TimeAggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeAggregation

`func (o *PatchNotificationRuleParametersDataAttributes) SetTimeAggregation(v int64)`

SetTimeAggregation sets TimeAggregation field to given value.

### HasTimeAggregation

`func (o *PatchNotificationRuleParametersDataAttributes) HasTimeAggregation() bool`

HasTimeAggregation returns a boolean if a field has been set.

### GetVersion

`func (o *PatchNotificationRuleParametersDataAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *PatchNotificationRuleParametersDataAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *PatchNotificationRuleParametersDataAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *PatchNotificationRuleParametersDataAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


