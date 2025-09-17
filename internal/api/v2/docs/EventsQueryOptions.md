# EventsQueryOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TimeOffset** | Pointer to **int64** | The time offset to apply to the query in seconds. | [optional] 
**Timezone** | Pointer to **string** | The timezone can be specified as GMT, UTC, an offset from UTC (like UTC+1), or as a Timezone Database identifier (like America/New_York). | [optional] [default to "UTC"]

## Methods

### NewEventsQueryOptions

`func NewEventsQueryOptions() *EventsQueryOptions`

NewEventsQueryOptions instantiates a new EventsQueryOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsQueryOptionsWithDefaults

`func NewEventsQueryOptionsWithDefaults() *EventsQueryOptions`

NewEventsQueryOptionsWithDefaults instantiates a new EventsQueryOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimeOffset

`func (o *EventsQueryOptions) GetTimeOffset() int64`

GetTimeOffset returns the TimeOffset field if non-nil, zero value otherwise.

### GetTimeOffsetOk

`func (o *EventsQueryOptions) GetTimeOffsetOk() (*int64, bool)`

GetTimeOffsetOk returns a tuple with the TimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeOffset

`func (o *EventsQueryOptions) SetTimeOffset(v int64)`

SetTimeOffset sets TimeOffset field to given value.

### HasTimeOffset

`func (o *EventsQueryOptions) HasTimeOffset() bool`

HasTimeOffset returns a boolean if a field has been set.

### GetTimezone

`func (o *EventsQueryOptions) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *EventsQueryOptions) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *EventsQueryOptions) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *EventsQueryOptions) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


