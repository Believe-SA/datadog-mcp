# SecurityMonitoringRuleThirdPartyOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultNotifications** | Pointer to **[]string** | Notification targets for the logs that do not correspond to any of the cases. | [optional] 
**DefaultStatus** | Pointer to [**SecurityMonitoringRuleSeverity**](SecurityMonitoringRuleSeverity.md) |  | [optional] 
**RootQueries** | Pointer to [**[]SecurityMonitoringThirdPartyRootQuery**](SecurityMonitoringThirdPartyRootQuery.md) | Queries to be combined with third party case queries. Each of them can have different group by fields, to aggregate differently based on the type of alert. | [optional] 
**SignalTitleTemplate** | Pointer to **string** | A template for the signal title; if omitted, the title is generated based on the case name. | [optional] 

## Methods

### NewSecurityMonitoringRuleThirdPartyOptions

`func NewSecurityMonitoringRuleThirdPartyOptions() *SecurityMonitoringRuleThirdPartyOptions`

NewSecurityMonitoringRuleThirdPartyOptions instantiates a new SecurityMonitoringRuleThirdPartyOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleThirdPartyOptionsWithDefaults

`func NewSecurityMonitoringRuleThirdPartyOptionsWithDefaults() *SecurityMonitoringRuleThirdPartyOptions`

NewSecurityMonitoringRuleThirdPartyOptionsWithDefaults instantiates a new SecurityMonitoringRuleThirdPartyOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultNotifications

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetDefaultNotifications() []string`

GetDefaultNotifications returns the DefaultNotifications field if non-nil, zero value otherwise.

### GetDefaultNotificationsOk

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetDefaultNotificationsOk() (*[]string, bool)`

GetDefaultNotificationsOk returns a tuple with the DefaultNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultNotifications

`func (o *SecurityMonitoringRuleThirdPartyOptions) SetDefaultNotifications(v []string)`

SetDefaultNotifications sets DefaultNotifications field to given value.

### HasDefaultNotifications

`func (o *SecurityMonitoringRuleThirdPartyOptions) HasDefaultNotifications() bool`

HasDefaultNotifications returns a boolean if a field has been set.

### GetDefaultStatus

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetDefaultStatus() SecurityMonitoringRuleSeverity`

GetDefaultStatus returns the DefaultStatus field if non-nil, zero value otherwise.

### GetDefaultStatusOk

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetDefaultStatusOk() (*SecurityMonitoringRuleSeverity, bool)`

GetDefaultStatusOk returns a tuple with the DefaultStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultStatus

`func (o *SecurityMonitoringRuleThirdPartyOptions) SetDefaultStatus(v SecurityMonitoringRuleSeverity)`

SetDefaultStatus sets DefaultStatus field to given value.

### HasDefaultStatus

`func (o *SecurityMonitoringRuleThirdPartyOptions) HasDefaultStatus() bool`

HasDefaultStatus returns a boolean if a field has been set.

### GetRootQueries

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetRootQueries() []SecurityMonitoringThirdPartyRootQuery`

GetRootQueries returns the RootQueries field if non-nil, zero value otherwise.

### GetRootQueriesOk

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetRootQueriesOk() (*[]SecurityMonitoringThirdPartyRootQuery, bool)`

GetRootQueriesOk returns a tuple with the RootQueries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootQueries

`func (o *SecurityMonitoringRuleThirdPartyOptions) SetRootQueries(v []SecurityMonitoringThirdPartyRootQuery)`

SetRootQueries sets RootQueries field to given value.

### HasRootQueries

`func (o *SecurityMonitoringRuleThirdPartyOptions) HasRootQueries() bool`

HasRootQueries returns a boolean if a field has been set.

### GetSignalTitleTemplate

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetSignalTitleTemplate() string`

GetSignalTitleTemplate returns the SignalTitleTemplate field if non-nil, zero value otherwise.

### GetSignalTitleTemplateOk

`func (o *SecurityMonitoringRuleThirdPartyOptions) GetSignalTitleTemplateOk() (*string, bool)`

GetSignalTitleTemplateOk returns a tuple with the SignalTitleTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalTitleTemplate

`func (o *SecurityMonitoringRuleThirdPartyOptions) SetSignalTitleTemplate(v string)`

SetSignalTitleTemplate sets SignalTitleTemplate field to given value.

### HasSignalTitleTemplate

`func (o *SecurityMonitoringRuleThirdPartyOptions) HasSignalTitleTemplate() bool`

HasSignalTitleTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


