# SecurityMonitoringThirdPartyRuleCaseCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Name of the case. | [optional] 
**Notifications** | Pointer to **[]string** | Notification targets for each case. | [optional] 
**Query** | Pointer to **string** | A query to map a third party event to this case. | [optional] 
**Status** | [**SecurityMonitoringRuleSeverity**](SecurityMonitoringRuleSeverity.md) |  | 

## Methods

### NewSecurityMonitoringThirdPartyRuleCaseCreate

`func NewSecurityMonitoringThirdPartyRuleCaseCreate(status SecurityMonitoringRuleSeverity, ) *SecurityMonitoringThirdPartyRuleCaseCreate`

NewSecurityMonitoringThirdPartyRuleCaseCreate instantiates a new SecurityMonitoringThirdPartyRuleCaseCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringThirdPartyRuleCaseCreateWithDefaults

`func NewSecurityMonitoringThirdPartyRuleCaseCreateWithDefaults() *SecurityMonitoringThirdPartyRuleCaseCreate`

NewSecurityMonitoringThirdPartyRuleCaseCreateWithDefaults instantiates a new SecurityMonitoringThirdPartyRuleCaseCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNotifications

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetNotifications() []string`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetNotificationsOk() (*[]string, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) SetNotifications(v []string)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.

### GetQuery

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetStatus

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetStatus() SecurityMonitoringRuleSeverity`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) GetStatusOk() (*SecurityMonitoringRuleSeverity, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SecurityMonitoringThirdPartyRuleCaseCreate) SetStatus(v SecurityMonitoringRuleSeverity)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


