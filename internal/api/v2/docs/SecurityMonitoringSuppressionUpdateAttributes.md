# SecurityMonitoringSuppressionUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataExclusionQuery** | Pointer to **string** | An exclusion query on the input data of the security rules, which could be logs, Agent events, or other types of data based on the security rule. Events matching this query are ignored by any detection rules referenced in the suppression rule. | [optional] 
**Description** | Pointer to **string** | A description for the suppression rule. | [optional] 
**Enabled** | Pointer to **bool** | Whether the suppression rule is enabled. | [optional] 
**ExpirationDate** | Pointer to **NullableInt64** | A Unix millisecond timestamp giving an expiration date for the suppression rule. After this date, it won&#39;t suppress signals anymore. If unset, the expiration date of the suppression rule is left untouched. If set to &#x60;null&#x60;, the expiration date is removed. | [optional] 
**Name** | Pointer to **string** | The name of the suppression rule. | [optional] 
**RuleQuery** | Pointer to **string** | The rule query of the suppression rule, with the same syntax as the search bar for detection rules. | [optional] 
**StartDate** | Pointer to **NullableInt64** | A Unix millisecond timestamp giving the start date for the suppression rule. After this date, it starts suppressing signals. If unset, the start date of the suppression rule is left untouched. If set to &#x60;null&#x60;, the start date is removed. | [optional] 
**SuppressionQuery** | Pointer to **string** | The suppression query of the suppression rule. If a signal matches this query, it is suppressed and not triggered. Same syntax as the queries to search signals in the signal explorer. | [optional] 
**Version** | Pointer to **int32** | The current version of the suppression. This is optional, but it can help prevent concurrent modifications. | [optional] 

## Methods

### NewSecurityMonitoringSuppressionUpdateAttributes

`func NewSecurityMonitoringSuppressionUpdateAttributes() *SecurityMonitoringSuppressionUpdateAttributes`

NewSecurityMonitoringSuppressionUpdateAttributes instantiates a new SecurityMonitoringSuppressionUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionUpdateAttributesWithDefaults

`func NewSecurityMonitoringSuppressionUpdateAttributesWithDefaults() *SecurityMonitoringSuppressionUpdateAttributes`

NewSecurityMonitoringSuppressionUpdateAttributesWithDefaults instantiates a new SecurityMonitoringSuppressionUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetDataExclusionQuery() string`

GetDataExclusionQuery returns the DataExclusionQuery field if non-nil, zero value otherwise.

### GetDataExclusionQueryOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetDataExclusionQueryOk() (*string, bool)`

GetDataExclusionQueryOk returns a tuple with the DataExclusionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataExclusionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetDataExclusionQuery(v string)`

SetDataExclusionQuery sets DataExclusionQuery field to given value.

### HasDataExclusionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasDataExclusionQuery() bool`

HasDataExclusionQuery returns a boolean if a field has been set.

### GetDescription

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetExpirationDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### SetExpirationDateNil

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetExpirationDateNil(b bool)`

 SetExpirationDateNil sets the value for ExpirationDate to be an explicit nil

### UnsetExpirationDate
`func (o *SecurityMonitoringSuppressionUpdateAttributes) UnsetExpirationDate()`

UnsetExpirationDate ensures that no value is present for ExpirationDate, not even an explicit nil
### GetName

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRuleQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetRuleQuery() string`

GetRuleQuery returns the RuleQuery field if non-nil, zero value otherwise.

### GetRuleQueryOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetRuleQueryOk() (*string, bool)`

GetRuleQueryOk returns a tuple with the RuleQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetRuleQuery(v string)`

SetRuleQuery sets RuleQuery field to given value.

### HasRuleQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasRuleQuery() bool`

HasRuleQuery returns a boolean if a field has been set.

### GetStartDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetStartDate() int64`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetStartDateOk() (*int64, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetStartDate(v int64)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### SetStartDateNil

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetStartDateNil(b bool)`

 SetStartDateNil sets the value for StartDate to be an explicit nil

### UnsetStartDate
`func (o *SecurityMonitoringSuppressionUpdateAttributes) UnsetStartDate()`

UnsetStartDate ensures that no value is present for StartDate, not even an explicit nil
### GetSuppressionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetSuppressionQuery() string`

GetSuppressionQuery returns the SuppressionQuery field if non-nil, zero value otherwise.

### GetSuppressionQueryOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetSuppressionQueryOk() (*string, bool)`

GetSuppressionQueryOk returns a tuple with the SuppressionQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetSuppressionQuery(v string)`

SetSuppressionQuery sets SuppressionQuery field to given value.

### HasSuppressionQuery

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasSuppressionQuery() bool`

HasSuppressionQuery returns a boolean if a field has been set.

### GetVersion

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringSuppressionUpdateAttributes) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringSuppressionUpdateAttributes) SetVersion(v int32)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringSuppressionUpdateAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


