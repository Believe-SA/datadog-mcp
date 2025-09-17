# DowntimeScheduleCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recurrences** | [**[]DowntimeScheduleRecurrenceCreateUpdateRequest**](DowntimeScheduleRecurrenceCreateUpdateRequest.md) | A list of downtime recurrences. | 
**Timezone** | Pointer to **string** | The timezone in which to schedule the downtime. | [optional] [default to "UTC"]
**End** | Pointer to **NullableTime** | ISO-8601 Datetime to end the downtime. Must include a UTC offset of zero. If not provided, the downtime continues forever. | [optional] 
**Start** | Pointer to **NullableTime** | ISO-8601 Datetime to start the downtime. Must include a UTC offset of zero. If not provided, the downtime starts the moment it is created. | [optional] 

## Methods

### NewDowntimeScheduleCreateRequest

`func NewDowntimeScheduleCreateRequest(recurrences []DowntimeScheduleRecurrenceCreateUpdateRequest, ) *DowntimeScheduleCreateRequest`

NewDowntimeScheduleCreateRequest instantiates a new DowntimeScheduleCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleCreateRequestWithDefaults

`func NewDowntimeScheduleCreateRequestWithDefaults() *DowntimeScheduleCreateRequest`

NewDowntimeScheduleCreateRequestWithDefaults instantiates a new DowntimeScheduleCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecurrences

`func (o *DowntimeScheduleCreateRequest) GetRecurrences() []DowntimeScheduleRecurrenceCreateUpdateRequest`

GetRecurrences returns the Recurrences field if non-nil, zero value otherwise.

### GetRecurrencesOk

`func (o *DowntimeScheduleCreateRequest) GetRecurrencesOk() (*[]DowntimeScheduleRecurrenceCreateUpdateRequest, bool)`

GetRecurrencesOk returns a tuple with the Recurrences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrences

`func (o *DowntimeScheduleCreateRequest) SetRecurrences(v []DowntimeScheduleRecurrenceCreateUpdateRequest)`

SetRecurrences sets Recurrences field to given value.


### GetTimezone

`func (o *DowntimeScheduleCreateRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *DowntimeScheduleCreateRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *DowntimeScheduleCreateRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *DowntimeScheduleCreateRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetEnd

`func (o *DowntimeScheduleCreateRequest) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleCreateRequest) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleCreateRequest) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleCreateRequest) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleCreateRequest) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleCreateRequest) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleCreateRequest) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleCreateRequest) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleCreateRequest) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleCreateRequest) HasStart() bool`

HasStart returns a boolean if a field has been set.

### SetStartNil

`func (o *DowntimeScheduleCreateRequest) SetStartNil(b bool)`

 SetStartNil sets the value for Start to be an explicit nil

### UnsetStart
`func (o *DowntimeScheduleCreateRequest) UnsetStart()`

UnsetStart ensures that no value is present for Start, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


