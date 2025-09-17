# DowntimeScheduleUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recurrences** | Pointer to [**[]DowntimeScheduleRecurrenceCreateUpdateRequest**](DowntimeScheduleRecurrenceCreateUpdateRequest.md) | A list of downtime recurrences. | [optional] 
**Timezone** | Pointer to **string** | The timezone in which to schedule the downtime. | [optional] [default to "UTC"]
**End** | Pointer to **NullableTime** | ISO-8601 Datetime to end the downtime. Must include a UTC offset of zero. If not provided, the downtime continues forever. | [optional] 
**Start** | Pointer to **NullableTime** | ISO-8601 Datetime to start the downtime. Must include a UTC offset of zero. If not provided, the downtime starts the moment it is created. | [optional] 

## Methods

### NewDowntimeScheduleUpdateRequest

`func NewDowntimeScheduleUpdateRequest() *DowntimeScheduleUpdateRequest`

NewDowntimeScheduleUpdateRequest instantiates a new DowntimeScheduleUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleUpdateRequestWithDefaults

`func NewDowntimeScheduleUpdateRequestWithDefaults() *DowntimeScheduleUpdateRequest`

NewDowntimeScheduleUpdateRequestWithDefaults instantiates a new DowntimeScheduleUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecurrences

`func (o *DowntimeScheduleUpdateRequest) GetRecurrences() []DowntimeScheduleRecurrenceCreateUpdateRequest`

GetRecurrences returns the Recurrences field if non-nil, zero value otherwise.

### GetRecurrencesOk

`func (o *DowntimeScheduleUpdateRequest) GetRecurrencesOk() (*[]DowntimeScheduleRecurrenceCreateUpdateRequest, bool)`

GetRecurrencesOk returns a tuple with the Recurrences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrences

`func (o *DowntimeScheduleUpdateRequest) SetRecurrences(v []DowntimeScheduleRecurrenceCreateUpdateRequest)`

SetRecurrences sets Recurrences field to given value.

### HasRecurrences

`func (o *DowntimeScheduleUpdateRequest) HasRecurrences() bool`

HasRecurrences returns a boolean if a field has been set.

### GetTimezone

`func (o *DowntimeScheduleUpdateRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *DowntimeScheduleUpdateRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *DowntimeScheduleUpdateRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *DowntimeScheduleUpdateRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetEnd

`func (o *DowntimeScheduleUpdateRequest) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleUpdateRequest) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleUpdateRequest) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleUpdateRequest) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleUpdateRequest) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleUpdateRequest) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleUpdateRequest) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleUpdateRequest) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleUpdateRequest) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleUpdateRequest) HasStart() bool`

HasStart returns a boolean if a field has been set.

### SetStartNil

`func (o *DowntimeScheduleUpdateRequest) SetStartNil(b bool)`

 SetStartNil sets the value for Start to be an explicit nil

### UnsetStart
`func (o *DowntimeScheduleUpdateRequest) UnsetStart()`

UnsetStart ensures that no value is present for Start, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


