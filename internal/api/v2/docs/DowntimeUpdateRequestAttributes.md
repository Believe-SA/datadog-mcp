# DowntimeUpdateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayTimezone** | Pointer to **NullableString** | The timezone in which to display the downtime&#39;s start and end times in Datadog applications. This is not used as an offset for scheduling. | [optional] [default to "UTC"]
**Message** | Pointer to **NullableString** | A message to include with notifications for this downtime. Email notifications can be sent to specific users by using the same &#x60;@username&#x60; notation as events. | [optional] 
**MonitorIdentifier** | Pointer to [**DowntimeMonitorIdentifier**](DowntimeMonitorIdentifier.md) |  | [optional] 
**MuteFirstRecoveryNotification** | Pointer to **bool** | If the first recovery notification during a downtime should be muted. | [optional] 
**NotifyEndStates** | Pointer to [**[]DowntimeNotifyEndStateTypes**](DowntimeNotifyEndStateTypes.md) | States that will trigger a monitor notification when the &#x60;notify_end_types&#x60; action occurs. | [optional] 
**NotifyEndTypes** | Pointer to [**[]DowntimeNotifyEndStateActions**](DowntimeNotifyEndStateActions.md) | Actions that will trigger a monitor notification if the downtime is in the &#x60;notify_end_types&#x60; state. | [optional] 
**Schedule** | Pointer to [**DowntimeScheduleUpdateRequest**](DowntimeScheduleUpdateRequest.md) |  | [optional] 
**Scope** | Pointer to **string** | The scope to which the downtime applies. Must follow the [common search syntax](https://docs.datadoghq.com/logs/explorer/search_syntax/). | [optional] 

## Methods

### NewDowntimeUpdateRequestAttributes

`func NewDowntimeUpdateRequestAttributes() *DowntimeUpdateRequestAttributes`

NewDowntimeUpdateRequestAttributes instantiates a new DowntimeUpdateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeUpdateRequestAttributesWithDefaults

`func NewDowntimeUpdateRequestAttributesWithDefaults() *DowntimeUpdateRequestAttributes`

NewDowntimeUpdateRequestAttributesWithDefaults instantiates a new DowntimeUpdateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayTimezone

`func (o *DowntimeUpdateRequestAttributes) GetDisplayTimezone() string`

GetDisplayTimezone returns the DisplayTimezone field if non-nil, zero value otherwise.

### GetDisplayTimezoneOk

`func (o *DowntimeUpdateRequestAttributes) GetDisplayTimezoneOk() (*string, bool)`

GetDisplayTimezoneOk returns a tuple with the DisplayTimezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTimezone

`func (o *DowntimeUpdateRequestAttributes) SetDisplayTimezone(v string)`

SetDisplayTimezone sets DisplayTimezone field to given value.

### HasDisplayTimezone

`func (o *DowntimeUpdateRequestAttributes) HasDisplayTimezone() bool`

HasDisplayTimezone returns a boolean if a field has been set.

### SetDisplayTimezoneNil

`func (o *DowntimeUpdateRequestAttributes) SetDisplayTimezoneNil(b bool)`

 SetDisplayTimezoneNil sets the value for DisplayTimezone to be an explicit nil

### UnsetDisplayTimezone
`func (o *DowntimeUpdateRequestAttributes) UnsetDisplayTimezone()`

UnsetDisplayTimezone ensures that no value is present for DisplayTimezone, not even an explicit nil
### GetMessage

`func (o *DowntimeUpdateRequestAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DowntimeUpdateRequestAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DowntimeUpdateRequestAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DowntimeUpdateRequestAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### SetMessageNil

`func (o *DowntimeUpdateRequestAttributes) SetMessageNil(b bool)`

 SetMessageNil sets the value for Message to be an explicit nil

### UnsetMessage
`func (o *DowntimeUpdateRequestAttributes) UnsetMessage()`

UnsetMessage ensures that no value is present for Message, not even an explicit nil
### GetMonitorIdentifier

`func (o *DowntimeUpdateRequestAttributes) GetMonitorIdentifier() DowntimeMonitorIdentifier`

GetMonitorIdentifier returns the MonitorIdentifier field if non-nil, zero value otherwise.

### GetMonitorIdentifierOk

`func (o *DowntimeUpdateRequestAttributes) GetMonitorIdentifierOk() (*DowntimeMonitorIdentifier, bool)`

GetMonitorIdentifierOk returns a tuple with the MonitorIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorIdentifier

`func (o *DowntimeUpdateRequestAttributes) SetMonitorIdentifier(v DowntimeMonitorIdentifier)`

SetMonitorIdentifier sets MonitorIdentifier field to given value.

### HasMonitorIdentifier

`func (o *DowntimeUpdateRequestAttributes) HasMonitorIdentifier() bool`

HasMonitorIdentifier returns a boolean if a field has been set.

### GetMuteFirstRecoveryNotification

`func (o *DowntimeUpdateRequestAttributes) GetMuteFirstRecoveryNotification() bool`

GetMuteFirstRecoveryNotification returns the MuteFirstRecoveryNotification field if non-nil, zero value otherwise.

### GetMuteFirstRecoveryNotificationOk

`func (o *DowntimeUpdateRequestAttributes) GetMuteFirstRecoveryNotificationOk() (*bool, bool)`

GetMuteFirstRecoveryNotificationOk returns a tuple with the MuteFirstRecoveryNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuteFirstRecoveryNotification

`func (o *DowntimeUpdateRequestAttributes) SetMuteFirstRecoveryNotification(v bool)`

SetMuteFirstRecoveryNotification sets MuteFirstRecoveryNotification field to given value.

### HasMuteFirstRecoveryNotification

`func (o *DowntimeUpdateRequestAttributes) HasMuteFirstRecoveryNotification() bool`

HasMuteFirstRecoveryNotification returns a boolean if a field has been set.

### GetNotifyEndStates

`func (o *DowntimeUpdateRequestAttributes) GetNotifyEndStates() []DowntimeNotifyEndStateTypes`

GetNotifyEndStates returns the NotifyEndStates field if non-nil, zero value otherwise.

### GetNotifyEndStatesOk

`func (o *DowntimeUpdateRequestAttributes) GetNotifyEndStatesOk() (*[]DowntimeNotifyEndStateTypes, bool)`

GetNotifyEndStatesOk returns a tuple with the NotifyEndStates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndStates

`func (o *DowntimeUpdateRequestAttributes) SetNotifyEndStates(v []DowntimeNotifyEndStateTypes)`

SetNotifyEndStates sets NotifyEndStates field to given value.

### HasNotifyEndStates

`func (o *DowntimeUpdateRequestAttributes) HasNotifyEndStates() bool`

HasNotifyEndStates returns a boolean if a field has been set.

### GetNotifyEndTypes

`func (o *DowntimeUpdateRequestAttributes) GetNotifyEndTypes() []DowntimeNotifyEndStateActions`

GetNotifyEndTypes returns the NotifyEndTypes field if non-nil, zero value otherwise.

### GetNotifyEndTypesOk

`func (o *DowntimeUpdateRequestAttributes) GetNotifyEndTypesOk() (*[]DowntimeNotifyEndStateActions, bool)`

GetNotifyEndTypesOk returns a tuple with the NotifyEndTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndTypes

`func (o *DowntimeUpdateRequestAttributes) SetNotifyEndTypes(v []DowntimeNotifyEndStateActions)`

SetNotifyEndTypes sets NotifyEndTypes field to given value.

### HasNotifyEndTypes

`func (o *DowntimeUpdateRequestAttributes) HasNotifyEndTypes() bool`

HasNotifyEndTypes returns a boolean if a field has been set.

### GetSchedule

`func (o *DowntimeUpdateRequestAttributes) GetSchedule() DowntimeScheduleUpdateRequest`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *DowntimeUpdateRequestAttributes) GetScheduleOk() (*DowntimeScheduleUpdateRequest, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *DowntimeUpdateRequestAttributes) SetSchedule(v DowntimeScheduleUpdateRequest)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *DowntimeUpdateRequestAttributes) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetScope

`func (o *DowntimeUpdateRequestAttributes) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *DowntimeUpdateRequestAttributes) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *DowntimeUpdateRequestAttributes) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *DowntimeUpdateRequestAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


