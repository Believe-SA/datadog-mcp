# CreateNotificationRuleParametersDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Field used to enable or disable the rule. | [optional] 
**Name** | **string** | Name of the notification rule. | 
**Selectors** | [**Selectors**](Selectors.md) |  | 
**Targets** | **[]string** | List of recipients to notify when a notification rule is triggered. Many different target types are supported, such as email addresses, Slack channels, and PagerDuty services. The appropriate integrations need to be properly configured to send notifications to the specified targets. | 
**TimeAggregation** | Pointer to **int64** | Time aggregation period (in seconds) is used to aggregate the results of the notification rule evaluation. Results are aggregated over a selected time frame using a rolling window, which updates with each new evaluation. Notifications are only sent for new issues discovered during the window. Time aggregation is only available for vulnerability-based notification rules. When omitted or set to 0, no aggregation is done. | [optional] 

## Methods

### NewCreateNotificationRuleParametersDataAttributes

`func NewCreateNotificationRuleParametersDataAttributes(name string, selectors Selectors, targets []string, ) *CreateNotificationRuleParametersDataAttributes`

NewCreateNotificationRuleParametersDataAttributes instantiates a new CreateNotificationRuleParametersDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateNotificationRuleParametersDataAttributesWithDefaults

`func NewCreateNotificationRuleParametersDataAttributesWithDefaults() *CreateNotificationRuleParametersDataAttributes`

NewCreateNotificationRuleParametersDataAttributesWithDefaults instantiates a new CreateNotificationRuleParametersDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *CreateNotificationRuleParametersDataAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CreateNotificationRuleParametersDataAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CreateNotificationRuleParametersDataAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CreateNotificationRuleParametersDataAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetName

`func (o *CreateNotificationRuleParametersDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateNotificationRuleParametersDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateNotificationRuleParametersDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetSelectors

`func (o *CreateNotificationRuleParametersDataAttributes) GetSelectors() Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *CreateNotificationRuleParametersDataAttributes) GetSelectorsOk() (*Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *CreateNotificationRuleParametersDataAttributes) SetSelectors(v Selectors)`

SetSelectors sets Selectors field to given value.


### GetTargets

`func (o *CreateNotificationRuleParametersDataAttributes) GetTargets() []string`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *CreateNotificationRuleParametersDataAttributes) GetTargetsOk() (*[]string, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *CreateNotificationRuleParametersDataAttributes) SetTargets(v []string)`

SetTargets sets Targets field to given value.


### GetTimeAggregation

`func (o *CreateNotificationRuleParametersDataAttributes) GetTimeAggregation() int64`

GetTimeAggregation returns the TimeAggregation field if non-nil, zero value otherwise.

### GetTimeAggregationOk

`func (o *CreateNotificationRuleParametersDataAttributes) GetTimeAggregationOk() (*int64, bool)`

GetTimeAggregationOk returns a tuple with the TimeAggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeAggregation

`func (o *CreateNotificationRuleParametersDataAttributes) SetTimeAggregation(v int64)`

SetTimeAggregation sets TimeAggregation field to given value.

### HasTimeAggregation

`func (o *CreateNotificationRuleParametersDataAttributes) HasTimeAggregation() bool`

HasTimeAggregation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


