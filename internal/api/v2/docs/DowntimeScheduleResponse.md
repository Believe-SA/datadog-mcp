# DowntimeScheduleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentDowntime** | Pointer to [**DowntimeScheduleCurrentDowntimeResponse**](DowntimeScheduleCurrentDowntimeResponse.md) |  | [optional] 
**Recurrences** | [**[]DowntimeScheduleRecurrenceResponse**](DowntimeScheduleRecurrenceResponse.md) | A list of downtime recurrences. | 
**Timezone** | Pointer to **string** | The timezone in which to schedule the downtime. This affects recurring start and end dates. Must match &#x60;display_timezone&#x60;. | [optional] [default to "UTC"]
**End** | Pointer to **NullableTime** | ISO-8601 Datetime to end the downtime. | [optional] 
**Start** | **time.Time** | ISO-8601 Datetime to start the downtime. | 

## Methods

### NewDowntimeScheduleResponse

`func NewDowntimeScheduleResponse(recurrences []DowntimeScheduleRecurrenceResponse, start time.Time, ) *DowntimeScheduleResponse`

NewDowntimeScheduleResponse instantiates a new DowntimeScheduleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleResponseWithDefaults

`func NewDowntimeScheduleResponseWithDefaults() *DowntimeScheduleResponse`

NewDowntimeScheduleResponseWithDefaults instantiates a new DowntimeScheduleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentDowntime

`func (o *DowntimeScheduleResponse) GetCurrentDowntime() DowntimeScheduleCurrentDowntimeResponse`

GetCurrentDowntime returns the CurrentDowntime field if non-nil, zero value otherwise.

### GetCurrentDowntimeOk

`func (o *DowntimeScheduleResponse) GetCurrentDowntimeOk() (*DowntimeScheduleCurrentDowntimeResponse, bool)`

GetCurrentDowntimeOk returns a tuple with the CurrentDowntime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentDowntime

`func (o *DowntimeScheduleResponse) SetCurrentDowntime(v DowntimeScheduleCurrentDowntimeResponse)`

SetCurrentDowntime sets CurrentDowntime field to given value.

### HasCurrentDowntime

`func (o *DowntimeScheduleResponse) HasCurrentDowntime() bool`

HasCurrentDowntime returns a boolean if a field has been set.

### GetRecurrences

`func (o *DowntimeScheduleResponse) GetRecurrences() []DowntimeScheduleRecurrenceResponse`

GetRecurrences returns the Recurrences field if non-nil, zero value otherwise.

### GetRecurrencesOk

`func (o *DowntimeScheduleResponse) GetRecurrencesOk() (*[]DowntimeScheduleRecurrenceResponse, bool)`

GetRecurrencesOk returns a tuple with the Recurrences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrences

`func (o *DowntimeScheduleResponse) SetRecurrences(v []DowntimeScheduleRecurrenceResponse)`

SetRecurrences sets Recurrences field to given value.


### GetTimezone

`func (o *DowntimeScheduleResponse) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *DowntimeScheduleResponse) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *DowntimeScheduleResponse) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *DowntimeScheduleResponse) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetEnd

`func (o *DowntimeScheduleResponse) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DowntimeScheduleResponse) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DowntimeScheduleResponse) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DowntimeScheduleResponse) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *DowntimeScheduleResponse) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *DowntimeScheduleResponse) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetStart

`func (o *DowntimeScheduleResponse) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleResponse) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleResponse) SetStart(v time.Time)`

SetStart sets Start field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


