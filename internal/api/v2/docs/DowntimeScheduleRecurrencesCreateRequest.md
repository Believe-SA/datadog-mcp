# DowntimeScheduleRecurrencesCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recurrences** | [**[]DowntimeScheduleRecurrenceCreateUpdateRequest**](DowntimeScheduleRecurrenceCreateUpdateRequest.md) | A list of downtime recurrences. | 
**Timezone** | Pointer to **string** | The timezone in which to schedule the downtime. | [optional] [default to "UTC"]

## Methods

### NewDowntimeScheduleRecurrencesCreateRequest

`func NewDowntimeScheduleRecurrencesCreateRequest(recurrences []DowntimeScheduleRecurrenceCreateUpdateRequest, ) *DowntimeScheduleRecurrencesCreateRequest`

NewDowntimeScheduleRecurrencesCreateRequest instantiates a new DowntimeScheduleRecurrencesCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleRecurrencesCreateRequestWithDefaults

`func NewDowntimeScheduleRecurrencesCreateRequestWithDefaults() *DowntimeScheduleRecurrencesCreateRequest`

NewDowntimeScheduleRecurrencesCreateRequestWithDefaults instantiates a new DowntimeScheduleRecurrencesCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecurrences

`func (o *DowntimeScheduleRecurrencesCreateRequest) GetRecurrences() []DowntimeScheduleRecurrenceCreateUpdateRequest`

GetRecurrences returns the Recurrences field if non-nil, zero value otherwise.

### GetRecurrencesOk

`func (o *DowntimeScheduleRecurrencesCreateRequest) GetRecurrencesOk() (*[]DowntimeScheduleRecurrenceCreateUpdateRequest, bool)`

GetRecurrencesOk returns a tuple with the Recurrences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurrences

`func (o *DowntimeScheduleRecurrencesCreateRequest) SetRecurrences(v []DowntimeScheduleRecurrenceCreateUpdateRequest)`

SetRecurrences sets Recurrences field to given value.


### GetTimezone

`func (o *DowntimeScheduleRecurrencesCreateRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *DowntimeScheduleRecurrencesCreateRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *DowntimeScheduleRecurrencesCreateRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *DowntimeScheduleRecurrencesCreateRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


