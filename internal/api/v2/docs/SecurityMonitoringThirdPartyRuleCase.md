# SecurityMonitoringThirdPartyRuleCase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomStatus** | Pointer to [**SecurityMonitoringRuleSeverity**](SecurityMonitoringRuleSeverity.md) |  | [optional] 
**Name** | Pointer to **string** | Name of the case. | [optional] 
**Notifications** | Pointer to **[]string** | Notification targets for each rule case. | [optional] 
**Query** | Pointer to **string** | A query to map a third party event to this case. | [optional] 
**Status** | Pointer to [**SecurityMonitoringRuleSeverity**](SecurityMonitoringRuleSeverity.md) |  | [optional] 

## Methods

### NewSecurityMonitoringThirdPartyRuleCase

`func NewSecurityMonitoringThirdPartyRuleCase() *SecurityMonitoringThirdPartyRuleCase`

NewSecurityMonitoringThirdPartyRuleCase instantiates a new SecurityMonitoringThirdPartyRuleCase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringThirdPartyRuleCaseWithDefaults

`func NewSecurityMonitoringThirdPartyRuleCaseWithDefaults() *SecurityMonitoringThirdPartyRuleCase`

NewSecurityMonitoringThirdPartyRuleCaseWithDefaults instantiates a new SecurityMonitoringThirdPartyRuleCase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) GetCustomStatus() SecurityMonitoringRuleSeverity`

GetCustomStatus returns the CustomStatus field if non-nil, zero value otherwise.

### GetCustomStatusOk

`func (o *SecurityMonitoringThirdPartyRuleCase) GetCustomStatusOk() (*SecurityMonitoringRuleSeverity, bool)`

GetCustomStatusOk returns a tuple with the CustomStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) SetCustomStatus(v SecurityMonitoringRuleSeverity)`

SetCustomStatus sets CustomStatus field to given value.

### HasCustomStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) HasCustomStatus() bool`

HasCustomStatus returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringThirdPartyRuleCase) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringThirdPartyRuleCase) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringThirdPartyRuleCase) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringThirdPartyRuleCase) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNotifications

`func (o *SecurityMonitoringThirdPartyRuleCase) GetNotifications() []string`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *SecurityMonitoringThirdPartyRuleCase) GetNotificationsOk() (*[]string, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *SecurityMonitoringThirdPartyRuleCase) SetNotifications(v []string)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *SecurityMonitoringThirdPartyRuleCase) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.

### GetQuery

`func (o *SecurityMonitoringThirdPartyRuleCase) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SecurityMonitoringThirdPartyRuleCase) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SecurityMonitoringThirdPartyRuleCase) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SecurityMonitoringThirdPartyRuleCase) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) GetStatus() SecurityMonitoringRuleSeverity`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SecurityMonitoringThirdPartyRuleCase) GetStatusOk() (*SecurityMonitoringRuleSeverity, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) SetStatus(v SecurityMonitoringRuleSeverity)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SecurityMonitoringThirdPartyRuleCase) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


