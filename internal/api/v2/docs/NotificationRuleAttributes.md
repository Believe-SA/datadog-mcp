# NotificationRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **int64** | Date as Unix timestamp in milliseconds. | 
**CreatedBy** | [**RuleUser**](RuleUser.md) |  | 
**Enabled** | **bool** | Field used to enable or disable the rule. | 
**ModifiedAt** | **int64** | Date as Unix timestamp in milliseconds. | 
**ModifiedBy** | [**RuleUser**](RuleUser.md) |  | 
**Name** | **string** | Name of the notification rule. | 
**Selectors** | [**Selectors**](Selectors.md) |  | 
**Targets** | **[]string** | List of recipients to notify when a notification rule is triggered. Many different target types are supported, such as email addresses, Slack channels, and PagerDuty services. The appropriate integrations need to be properly configured to send notifications to the specified targets. | 
**TimeAggregation** | Pointer to **int64** | Time aggregation period (in seconds) is used to aggregate the results of the notification rule evaluation. Results are aggregated over a selected time frame using a rolling window, which updates with each new evaluation. Notifications are only sent for new issues discovered during the window. Time aggregation is only available for vulnerability-based notification rules. When omitted or set to 0, no aggregation is done. | [optional] 
**Version** | **int64** | Version of the notification rule. It is updated when the rule is modified. | 

## Methods

### NewNotificationRuleAttributes

`func NewNotificationRuleAttributes(createdAt int64, createdBy RuleUser, enabled bool, modifiedAt int64, modifiedBy RuleUser, name string, selectors Selectors, targets []string, version int64, ) *NotificationRuleAttributes`

NewNotificationRuleAttributes instantiates a new NotificationRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationRuleAttributesWithDefaults

`func NewNotificationRuleAttributesWithDefaults() *NotificationRuleAttributes`

NewNotificationRuleAttributesWithDefaults instantiates a new NotificationRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *NotificationRuleAttributes) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *NotificationRuleAttributes) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *NotificationRuleAttributes) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.


### GetCreatedBy

`func (o *NotificationRuleAttributes) GetCreatedBy() RuleUser`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *NotificationRuleAttributes) GetCreatedByOk() (*RuleUser, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *NotificationRuleAttributes) SetCreatedBy(v RuleUser)`

SetCreatedBy sets CreatedBy field to given value.


### GetEnabled

`func (o *NotificationRuleAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *NotificationRuleAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *NotificationRuleAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetModifiedAt

`func (o *NotificationRuleAttributes) GetModifiedAt() int64`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *NotificationRuleAttributes) GetModifiedAtOk() (*int64, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *NotificationRuleAttributes) SetModifiedAt(v int64)`

SetModifiedAt sets ModifiedAt field to given value.


### GetModifiedBy

`func (o *NotificationRuleAttributes) GetModifiedBy() RuleUser`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *NotificationRuleAttributes) GetModifiedByOk() (*RuleUser, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *NotificationRuleAttributes) SetModifiedBy(v RuleUser)`

SetModifiedBy sets ModifiedBy field to given value.


### GetName

`func (o *NotificationRuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NotificationRuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NotificationRuleAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetSelectors

`func (o *NotificationRuleAttributes) GetSelectors() Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *NotificationRuleAttributes) GetSelectorsOk() (*Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *NotificationRuleAttributes) SetSelectors(v Selectors)`

SetSelectors sets Selectors field to given value.


### GetTargets

`func (o *NotificationRuleAttributes) GetTargets() []string`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *NotificationRuleAttributes) GetTargetsOk() (*[]string, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *NotificationRuleAttributes) SetTargets(v []string)`

SetTargets sets Targets field to given value.


### GetTimeAggregation

`func (o *NotificationRuleAttributes) GetTimeAggregation() int64`

GetTimeAggregation returns the TimeAggregation field if non-nil, zero value otherwise.

### GetTimeAggregationOk

`func (o *NotificationRuleAttributes) GetTimeAggregationOk() (*int64, bool)`

GetTimeAggregationOk returns a tuple with the TimeAggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeAggregation

`func (o *NotificationRuleAttributes) SetTimeAggregation(v int64)`

SetTimeAggregation sets TimeAggregation field to given value.

### HasTimeAggregation

`func (o *NotificationRuleAttributes) HasTimeAggregation() bool`

HasTimeAggregation returns a boolean if a field has been set.

### GetVersion

`func (o *NotificationRuleAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *NotificationRuleAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *NotificationRuleAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


