# DowntimeScheduleRecurrencesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentDowntime** | Pointer to [**DowntimeScheduleCurrentDowntimeResponse**](DowntimeScheduleCurrentDowntimeResponse.md) |  | [optional] 
**Recurrences** | [**[]DowntimeScheduleRecurrenceResponse**](DowntimeScheduleRecurrenceResponse.md) | A list of downtime recurrences. | 
**Timezone** | Pointer to **string** | The timezone in which to schedule the downtime. This affects recurring start and end dates. Must match &#x60;display_timezone&#x60;. | [optional] [default to "UTC"]

## Methods

### NewDowntimeScheduleRecurrencesResponse

`func NewDowntimeScheduleRecurrencesResponse(recurrences []DowntimeScheduleRecurrenceResponse, ) *DowntimeScheduleRecurrencesResponse`

NewDowntimeScheduleRecurrencesResponse instantiates a new DowntimeScheduleRecurrencesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleRecurrencesResponseWithDefaults

`func NewDowntimeScheduleRecurrencesResponseWithDefaults() *DowntimeScheduleRecurrencesResponse`

NewDowntimeScheduleRecurrencesResponseWithDefaults instantiates a new DowntimeScheduleRecurrencesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentDowntime

`func (o *DowntimeScheduleRecurrencesResponse) GetCurrentDowntime() DowntimeScheduleCurrentDowntimeResponse`

GetCurrentDowntime returns the CurrentDowntime field if non-nil, zero value otherwise.

### GetCurrentDowntimeOk

`func (o *DowntimeScheduleRecurrencesResponse) GetCurrentDowntimeOk() (*DowntimeScheduleCurrentDowntimeResponse, bool)`

GetCurrentDowntimeOk returns a tuple with the CurrentDowntime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentDowntime

`func (o *DowntimeScheduleRecurrencesResponse) SetCurrentDowntime(v DowntimeScheduleCurrentDowntimeResponse)`

SetCurrentDowntime sets CurrentDowntime field to given value.

### HasCurrentDowntime

`func (o *DowntimeScheduleRecurrencesResponse) HasCurrentDowntime() bool`

HasCurrentDowntime returns a boolean if a field has been set.

### GetRecurrences

`func (o *DowntimeScheduleRecurrencesResponse) GetRecurrences() []DowntimeScheduleRecurrenceResponse`

GetRecurrences returns the Recurrences field if non-nil, zero value otherwise.

### GetRecurrencesOk

`func (o *DowntimeScheduleRecurrencesResponse) GetRecurrencesOk() (*[]DowntimeScheduleRecurrenceResponse, bool)`

GetRecurrencesOk returns a tuple with the Recurrences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrences

`func (o *DowntimeScheduleRecurrencesResponse) SetRecurrences(v []DowntimeScheduleRecurrenceResponse)`

SetRecurrences sets Recurrences field to given value.


### GetTimezone

`func (o *DowntimeScheduleRecurrencesResponse) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *DowntimeScheduleRecurrencesResponse) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *DowntimeScheduleRecurrencesResponse) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *DowntimeScheduleRecurrencesResponse) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


