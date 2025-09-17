# SecurityMonitoringSuppressionCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataExclusionQuery** | Pointer to **string** | An exclusion query on the input data of the security rules, which could be logs, Agent events, or other types of data based on the security rule. Events matching this query are ignored by any detection rules referenced in the suppression rule. | [optional] 
**Description** | Pointer to **string** | A description for the suppression rule. | [optional] 
**Enabled** | **bool** | Whether the suppression rule is enabled. | 
**ExpirationDate** | Pointer to **int64** | A Unix millisecond timestamp giving an expiration date for the suppression rule. After this date, it won&#39;t suppress signals anymore. | [optional] 
**Name** | **string** | The name of the suppression rule. | 
**RuleQuery** | **string** | The rule query of the suppression rule, with the same syntax as the search bar for detection rules. | 
**StartDate** | Pointer to **int64** | A Unix millisecond timestamp giving the start date for the suppression rule. After this date, it starts suppressing signals. | [optional] 
**SuppressionQuery** | Pointer to **string** | The suppression query of the suppression rule. If a signal matches this query, it is suppressed and is not triggered. It uses the same syntax as the queries to search signals in the Signals Explorer. | [optional] 

## Methods

### NewSecurityMonitoringSuppressionCreateAttributes

`func NewSecurityMonitoringSuppressionCreateAttributes(enabled bool, name string, ruleQuery string, ) *SecurityMonitoringSuppressionCreateAttributes`

NewSecurityMonitoringSuppressionCreateAttributes instantiates a new SecurityMonitoringSuppressionCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionCreateAttributesWithDefaults

`func NewSecurityMonitoringSuppressionCreateAttributesWithDefaults() *SecurityMonitoringSuppressionCreateAttributes`

NewSecurityMonitoringSuppressionCreateAttributesWithDefaults instantiates a new SecurityMonitoringSuppressionCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetDataExclusionQuery() string`

GetDataExclusionQuery returns the DataExclusionQuery field if non-nil, zero value otherwise.

### GetDataExclusionQueryOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetDataExclusionQueryOk() (*string, bool)`

GetDataExclusionQueryOk returns a tuple with the DataExclusionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetDataExclusionQuery(v string)`

SetDataExclusionQuery sets DataExclusionQuery field to given value.

### HasDataExclusionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) HasDataExclusionQuery() bool`

HasDataExclusionQuery returns a boolean if a field has been set.

### GetDescription

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SecurityMonitoringSuppressionCreateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetExpirationDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRuleQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetRuleQuery() string`

GetRuleQuery returns the RuleQuery field if non-nil, zero value otherwise.

### GetRuleQueryOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetRuleQueryOk() (*string, bool)`

GetRuleQueryOk returns a tuple with the RuleQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetRuleQuery(v string)`

SetRuleQuery sets RuleQuery field to given value.


### GetStartDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetStartDate() int64`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetStartDateOk() (*int64, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetStartDate(v int64)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *SecurityMonitoringSuppressionCreateAttributes) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### GetSuppressionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetSuppressionQuery() string`

GetSuppressionQuery returns the SuppressionQuery field if non-nil, zero value otherwise.

### GetSuppressionQueryOk

`func (o *SecurityMonitoringSuppressionCreateAttributes) GetSuppressionQueryOk() (*string, bool)`

GetSuppressionQueryOk returns a tuple with the SuppressionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) SetSuppressionQuery(v string)`

SetSuppressionQuery sets SuppressionQuery field to given value.

### HasSuppressionQuery

`func (o *SecurityMonitoringSuppressionCreateAttributes) HasSuppressionQuery() bool`

HasSuppressionQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


