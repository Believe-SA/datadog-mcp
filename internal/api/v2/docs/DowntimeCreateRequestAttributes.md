# DowntimeCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayTimezone** | Pointer to **NullableString** | The timezone in which to display the downtime&#39;s start and end times in Datadog applications. This is not used as an offset for scheduling. | [optional] [default to "UTC"]
**Message** | Pointer to **NullableString** | A message to include with notifications for this downtime. Email notifications can be sent to specific users by using the same &#x60;@username&#x60; notation as events. | [optional] 
**MonitorIdentifier** | [**DowntimeMonitorIdentifier**](DowntimeMonitorIdentifier.md) |  | 
**MuteFirstRecoveryNotification** | Pointer to **bool** | If the first recovery notification during a downtime should be muted. | [optional] 
**NotifyEndStates** | Pointer to [**[]DowntimeNotifyEndStateTypes**](DowntimeNotifyEndStateTypes.md) | States that will trigger a monitor notification when the &#x60;notify_end_types&#x60; action occurs. | [optional] 
**NotifyEndTypes** | Pointer to [**[]DowntimeNotifyEndStateActions**](DowntimeNotifyEndStateActions.md) | Actions that will trigger a monitor notification if the downtime is in the &#x60;notify_end_types&#x60; state. | [optional] 
**Schedule** | Pointer to [**DowntimeScheduleCreateRequest**](DowntimeScheduleCreateRequest.md) |  | [optional] 
**Scope** | **string** | The scope to which the downtime applies. Must follow the [common search syntax](https://docs.datadoghq.com/logs/explorer/search_syntax/). | 

## Methods

### NewDowntimeCreateRequestAttributes

`func NewDowntimeCreateRequestAttributes(monitorIdentifier DowntimeMonitorIdentifier, scope string, ) *DowntimeCreateRequestAttributes`

NewDowntimeCreateRequestAttributes instantiates a new DowntimeCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeCreateRequestAttributesWithDefaults

`func NewDowntimeCreateRequestAttributesWithDefaults() *DowntimeCreateRequestAttributes`

NewDowntimeCreateRequestAttributesWithDefaults instantiates a new DowntimeCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayTimezone

`func (o *DowntimeCreateRequestAttributes) GetDisplayTimezone() string`

GetDisplayTimezone returns the DisplayTimezone field if non-nil, zero value otherwise.

### GetDisplayTimezoneOk

`func (o *DowntimeCreateRequestAttributes) GetDisplayTimezoneOk() (*string, bool)`

GetDisplayTimezoneOk returns a tuple with the DisplayTimezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTimezone

`func (o *DowntimeCreateRequestAttributes) SetDisplayTimezone(v string)`

SetDisplayTimezone sets DisplayTimezone field to given value.

### HasDisplayTimezone

`func (o *DowntimeCreateRequestAttributes) HasDisplayTimezone() bool`

HasDisplayTimezone returns a boolean if a field has been set.

### SetDisplayTimezoneNil

`func (o *DowntimeCreateRequestAttributes) SetDisplayTimezoneNil(b bool)`

 SetDisplayTimezoneNil sets the value for DisplayTimezone to be an explicit nil

### UnsetDisplayTimezone
`func (o *DowntimeCreateRequestAttributes) UnsetDisplayTimezone()`

UnsetDisplayTimezone ensures that no value is present for DisplayTimezone, not even an explicit nil
### GetMessage

`func (o *DowntimeCreateRequestAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DowntimeCreateRequestAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DowntimeCreateRequestAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DowntimeCreateRequestAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### SetMessageNil

`func (o *DowntimeCreateRequestAttributes) SetMessageNil(b bool)`

 SetMessageNil sets the value for Message to be an explicit nil

### UnsetMessage
`func (o *DowntimeCreateRequestAttributes) UnsetMessage()`

UnsetMessage ensures that no value is present for Message, not even an explicit nil
### GetMonitorIdentifier

`func (o *DowntimeCreateRequestAttributes) GetMonitorIdentifier() DowntimeMonitorIdentifier`

GetMonitorIdentifier returns the MonitorIdentifier field if non-nil, zero value otherwise.

### GetMonitorIdentifierOk

`func (o *DowntimeCreateRequestAttributes) GetMonitorIdentifierOk() (*DowntimeMonitorIdentifier, bool)`

GetMonitorIdentifierOk returns a tuple with the MonitorIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorIdentifier

`func (o *DowntimeCreateRequestAttributes) SetMonitorIdentifier(v DowntimeMonitorIdentifier)`

SetMonitorIdentifier sets MonitorIdentifier field to given value.


### GetMuteFirstRecoveryNotification

`func (o *DowntimeCreateRequestAttributes) GetMuteFirstRecoveryNotification() bool`

GetMuteFirstRecoveryNotification returns the MuteFirstRecoveryNotification field if non-nil, zero value otherwise.

### GetMuteFirstRecoveryNotificationOk

`func (o *DowntimeCreateRequestAttributes) GetMuteFirstRecoveryNotificationOk() (*bool, bool)`

GetMuteFirstRecoveryNotificationOk returns a tuple with the MuteFirstRecoveryNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuteFirstRecoveryNotification

`func (o *DowntimeCreateRequestAttributes) SetMuteFirstRecoveryNotification(v bool)`

SetMuteFirstRecoveryNotification sets MuteFirstRecoveryNotification field to given value.

### HasMuteFirstRecoveryNotification

`func (o *DowntimeCreateRequestAttributes) HasMuteFirstRecoveryNotification() bool`

HasMuteFirstRecoveryNotification returns a boolean if a field has been set.

### GetNotifyEndStates

`func (o *DowntimeCreateRequestAttributes) GetNotifyEndStates() []DowntimeNotifyEndStateTypes`

GetNotifyEndStates returns the NotifyEndStates field if non-nil, zero value otherwise.

### GetNotifyEndStatesOk

`func (o *DowntimeCreateRequestAttributes) GetNotifyEndStatesOk() (*[]DowntimeNotifyEndStateTypes, bool)`

GetNotifyEndStatesOk returns a tuple with the NotifyEndStates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndStates

`func (o *DowntimeCreateRequestAttributes) SetNotifyEndStates(v []DowntimeNotifyEndStateTypes)`

SetNotifyEndStates sets NotifyEndStates field to given value.

### HasNotifyEndStates

`func (o *DowntimeCreateRequestAttributes) HasNotifyEndStates() bool`

HasNotifyEndStates returns a boolean if a field has been set.

### GetNotifyEndTypes

`func (o *DowntimeCreateRequestAttributes) GetNotifyEndTypes() []DowntimeNotifyEndStateActions`

GetNotifyEndTypes returns the NotifyEndTypes field if non-nil, zero value otherwise.

### GetNotifyEndTypesOk

`func (o *DowntimeCreateRequestAttributes) GetNotifyEndTypesOk() (*[]DowntimeNotifyEndStateActions, bool)`

GetNotifyEndTypesOk returns a tuple with the NotifyEndTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndTypes

`func (o *DowntimeCreateRequestAttributes) SetNotifyEndTypes(v []DowntimeNotifyEndStateActions)`

SetNotifyEndTypes sets NotifyEndTypes field to given value.

### HasNotifyEndTypes

`func (o *DowntimeCreateRequestAttributes) HasNotifyEndTypes() bool`

HasNotifyEndTypes returns a boolean if a field has been set.

### GetSchedule

`func (o *DowntimeCreateRequestAttributes) GetSchedule() DowntimeScheduleCreateRequest`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *DowntimeCreateRequestAttributes) GetScheduleOk() (*DowntimeScheduleCreateRequest, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *DowntimeCreateRequestAttributes) SetSchedule(v DowntimeScheduleCreateRequest)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *DowntimeCreateRequestAttributes) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetScope

`func (o *DowntimeCreateRequestAttributes) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *DowntimeCreateRequestAttributes) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *DowntimeCreateRequestAttributes) SetScope(v string)`

SetScope sets Scope field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


