# DowntimeResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Canceled** | Pointer to **NullableTime** | Time that the downtime was canceled. | [optional] 
**Created** | Pointer to **time.Time** | Creation time of the downtime. | [optional] 
**DisplayTimezone** | Pointer to **NullableString** | The timezone in which to display the downtime&#39;s start and end times in Datadog applications. This is not used as an offset for scheduling. | [optional] [default to "UTC"]
**Message** | Pointer to **NullableString** | A message to include with notifications for this downtime. Email notifications can be sent to specific users by using the same &#x60;@username&#x60; notation as events. | [optional] 
**Modified** | Pointer to **time.Time** | Time that the downtime was last modified. | [optional] 
**MonitorIdentifier** | Pointer to [**DowntimeMonitorIdentifier**](DowntimeMonitorIdentifier.md) |  | [optional] 
**MuteFirstRecoveryNotification** | Pointer to **bool** | If the first recovery notification during a downtime should be muted. | [optional] 
**NotifyEndStates** | Pointer to [**[]DowntimeNotifyEndStateTypes**](DowntimeNotifyEndStateTypes.md) | States that will trigger a monitor notification when the &#x60;notify_end_types&#x60; action occurs. | [optional] 
**NotifyEndTypes** | Pointer to [**[]DowntimeNotifyEndStateActions**](DowntimeNotifyEndStateActions.md) | Actions that will trigger a monitor notification if the downtime is in the &#x60;notify_end_types&#x60; state. | [optional] 
**Schedule** | Pointer to [**DowntimeScheduleResponse**](DowntimeScheduleResponse.md) |  | [optional] 
**Scope** | Pointer to **string** | The scope to which the downtime applies. Must follow the [common search syntax](https://docs.datadoghq.com/logs/explorer/search_syntax/). | [optional] 
**Status** | Pointer to [**DowntimeStatus**](DowntimeStatus.md) |  | [optional] 

## Methods

### NewDowntimeResponseAttributes

`func NewDowntimeResponseAttributes() *DowntimeResponseAttributes`

NewDowntimeResponseAttributes instantiates a new DowntimeResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeResponseAttributesWithDefaults

`func NewDowntimeResponseAttributesWithDefaults() *DowntimeResponseAttributes`

NewDowntimeResponseAttributesWithDefaults instantiates a new DowntimeResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCanceled

`func (o *DowntimeResponseAttributes) GetCanceled() time.Time`

GetCanceled returns the Canceled field if non-nil, zero value otherwise.

### GetCanceledOk

`func (o *DowntimeResponseAttributes) GetCanceledOk() (*time.Time, bool)`

GetCanceledOk returns a tuple with the Canceled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanceled

`func (o *DowntimeResponseAttributes) SetCanceled(v time.Time)`

SetCanceled sets Canceled field to given value.

### HasCanceled

`func (o *DowntimeResponseAttributes) HasCanceled() bool`

HasCanceled returns a boolean if a field has been set.

### SetCanceledNil

`func (o *DowntimeResponseAttributes) SetCanceledNil(b bool)`

 SetCanceledNil sets the value for Canceled to be an explicit nil

### UnsetCanceled
`func (o *DowntimeResponseAttributes) UnsetCanceled()`

UnsetCanceled ensures that no value is present for Canceled, not even an explicit nil
### GetCreated

`func (o *DowntimeResponseAttributes) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *DowntimeResponseAttributes) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *DowntimeResponseAttributes) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *DowntimeResponseAttributes) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetDisplayTimezone

`func (o *DowntimeResponseAttributes) GetDisplayTimezone() string`

GetDisplayTimezone returns the DisplayTimezone field if non-nil, zero value otherwise.

### GetDisplayTimezoneOk

`func (o *DowntimeResponseAttributes) GetDisplayTimezoneOk() (*string, bool)`

GetDisplayTimezoneOk returns a tuple with the DisplayTimezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTimezone

`func (o *DowntimeResponseAttributes) SetDisplayTimezone(v string)`

SetDisplayTimezone sets DisplayTimezone field to given value.

### HasDisplayTimezone

`func (o *DowntimeResponseAttributes) HasDisplayTimezone() bool`

HasDisplayTimezone returns a boolean if a field has been set.

### SetDisplayTimezoneNil

`func (o *DowntimeResponseAttributes) SetDisplayTimezoneNil(b bool)`

 SetDisplayTimezoneNil sets the value for DisplayTimezone to be an explicit nil

### UnsetDisplayTimezone
`func (o *DowntimeResponseAttributes) UnsetDisplayTimezone()`

UnsetDisplayTimezone ensures that no value is present for DisplayTimezone, not even an explicit nil
### GetMessage

`func (o *DowntimeResponseAttributes) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DowntimeResponseAttributes) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DowntimeResponseAttributes) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *DowntimeResponseAttributes) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### SetMessageNil

`func (o *DowntimeResponseAttributes) SetMessageNil(b bool)`

 SetMessageNil sets the value for Message to be an explicit nil

### UnsetMessage
`func (o *DowntimeResponseAttributes) UnsetMessage()`

UnsetMessage ensures that no value is present for Message, not even an explicit nil
### GetModified

`func (o *DowntimeResponseAttributes) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *DowntimeResponseAttributes) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *DowntimeResponseAttributes) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *DowntimeResponseAttributes) HasModified() bool`

HasModified returns a boolean if a field has been set.

### GetMonitorIdentifier

`func (o *DowntimeResponseAttributes) GetMonitorIdentifier() DowntimeMonitorIdentifier`

GetMonitorIdentifier returns the MonitorIdentifier field if non-nil, zero value otherwise.

### GetMonitorIdentifierOk

`func (o *DowntimeResponseAttributes) GetMonitorIdentifierOk() (*DowntimeMonitorIdentifier, bool)`

GetMonitorIdentifierOk returns a tuple with the MonitorIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorIdentifier

`func (o *DowntimeResponseAttributes) SetMonitorIdentifier(v DowntimeMonitorIdentifier)`

SetMonitorIdentifier sets MonitorIdentifier field to given value.

### HasMonitorIdentifier

`func (o *DowntimeResponseAttributes) HasMonitorIdentifier() bool`

HasMonitorIdentifier returns a boolean if a field has been set.

### GetMuteFirstRecoveryNotification

`func (o *DowntimeResponseAttributes) GetMuteFirstRecoveryNotification() bool`

GetMuteFirstRecoveryNotification returns the MuteFirstRecoveryNotification field if non-nil, zero value otherwise.

### GetMuteFirstRecoveryNotificationOk

`func (o *DowntimeResponseAttributes) GetMuteFirstRecoveryNotificationOk() (*bool, bool)`

GetMuteFirstRecoveryNotificationOk returns a tuple with the MuteFirstRecoveryNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuteFirstRecoveryNotification

`func (o *DowntimeResponseAttributes) SetMuteFirstRecoveryNotification(v bool)`

SetMuteFirstRecoveryNotification sets MuteFirstRecoveryNotification field to given value.

### HasMuteFirstRecoveryNotification

`func (o *DowntimeResponseAttributes) HasMuteFirstRecoveryNotification() bool`

HasMuteFirstRecoveryNotification returns a boolean if a field has been set.

### GetNotifyEndStates

`func (o *DowntimeResponseAttributes) GetNotifyEndStates() []DowntimeNotifyEndStateTypes`

GetNotifyEndStates returns the NotifyEndStates field if non-nil, zero value otherwise.

### GetNotifyEndStatesOk

`func (o *DowntimeResponseAttributes) GetNotifyEndStatesOk() (*[]DowntimeNotifyEndStateTypes, bool)`

GetNotifyEndStatesOk returns a tuple with the NotifyEndStates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndStates

`func (o *DowntimeResponseAttributes) SetNotifyEndStates(v []DowntimeNotifyEndStateTypes)`

SetNotifyEndStates sets NotifyEndStates field to given value.

### HasNotifyEndStates

`func (o *DowntimeResponseAttributes) HasNotifyEndStates() bool`

HasNotifyEndStates returns a boolean if a field has been set.

### GetNotifyEndTypes

`func (o *DowntimeResponseAttributes) GetNotifyEndTypes() []DowntimeNotifyEndStateActions`

GetNotifyEndTypes returns the NotifyEndTypes field if non-nil, zero value otherwise.

### GetNotifyEndTypesOk

`func (o *DowntimeResponseAttributes) GetNotifyEndTypesOk() (*[]DowntimeNotifyEndStateActions, bool)`

GetNotifyEndTypesOk returns a tuple with the NotifyEndTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyEndTypes

`func (o *DowntimeResponseAttributes) SetNotifyEndTypes(v []DowntimeNotifyEndStateActions)`

SetNotifyEndTypes sets NotifyEndTypes field to given value.

### HasNotifyEndTypes

`func (o *DowntimeResponseAttributes) HasNotifyEndTypes() bool`

HasNotifyEndTypes returns a boolean if a field has been set.

### GetSchedule

`func (o *DowntimeResponseAttributes) GetSchedule() DowntimeScheduleResponse`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *DowntimeResponseAttributes) GetScheduleOk() (*DowntimeScheduleResponse, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *DowntimeResponseAttributes) SetSchedule(v DowntimeScheduleResponse)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *DowntimeResponseAttributes) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetScope

`func (o *DowntimeResponseAttributes) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *DowntimeResponseAttributes) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *DowntimeResponseAttributes) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *DowntimeResponseAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetStatus

`func (o *DowntimeResponseAttributes) GetStatus() DowntimeStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DowntimeResponseAttributes) GetStatusOk() (*DowntimeStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DowntimeResponseAttributes) SetStatus(v DowntimeStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DowntimeResponseAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


