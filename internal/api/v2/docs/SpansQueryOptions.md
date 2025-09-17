# SpansQueryOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TimeOffset** | Pointer to **int64** | The time offset (in seconds) to apply to the query. | [optional] 
**Timezone** | Pointer to **string** | The timezone can be specified as GMT, UTC, an offset from UTC (like UTC+1), or as a Timezone Database identifier (like America/New_York). | [optional] [default to "UTC"]

## Methods

### NewSpansQueryOptions

`func NewSpansQueryOptions() *SpansQueryOptions`

NewSpansQueryOptions instantiates a new SpansQueryOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansQueryOptionsWithDefaults

`func NewSpansQueryOptionsWithDefaults() *SpansQueryOptions`

NewSpansQueryOptionsWithDefaults instantiates a new SpansQueryOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimeOffset

`func (o *SpansQueryOptions) GetTimeOffset() int64`

GetTimeOffset returns the TimeOffset field if non-nil, zero value otherwise.

### GetTimeOffsetOk

`func (o *SpansQueryOptions) GetTimeOffsetOk() (*int64, bool)`

GetTimeOffsetOk returns a tuple with the TimeOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeOffset

`func (o *SpansQueryOptions) SetTimeOffset(v int64)`

SetTimeOffset sets TimeOffset field to given value.

### HasTimeOffset

`func (o *SpansQueryOptions) HasTimeOffset() bool`

HasTimeOffset returns a boolean if a field has been set.

### GetTimezone

`func (o *SpansQueryOptions) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SpansQueryOptions) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SpansQueryOptions) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SpansQueryOptions) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


