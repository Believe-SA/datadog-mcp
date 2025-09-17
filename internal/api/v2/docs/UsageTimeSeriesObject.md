# UsageTimeSeriesObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Timestamp** | Pointer to **time.Time** | Datetime in ISO-8601 format, UTC. The hour for the usage. | [optional] 
**Value** | Pointer to **NullableInt64** | Contains the number measured for the given usage_type during the hour. | [optional] 

## Methods

### NewUsageTimeSeriesObject

`func NewUsageTimeSeriesObject() *UsageTimeSeriesObject`

NewUsageTimeSeriesObject instantiates a new UsageTimeSeriesObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageTimeSeriesObjectWithDefaults

`func NewUsageTimeSeriesObjectWithDefaults() *UsageTimeSeriesObject`

NewUsageTimeSeriesObjectWithDefaults instantiates a new UsageTimeSeriesObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimestamp

`func (o *UsageTimeSeriesObject) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *UsageTimeSeriesObject) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *UsageTimeSeriesObject) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *UsageTimeSeriesObject) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetValue

`func (o *UsageTimeSeriesObject) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *UsageTimeSeriesObject) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *UsageTimeSeriesObject) SetValue(v int64)`

SetValue sets Value field to given value.

### HasValue

`func (o *UsageTimeSeriesObject) HasValue() bool`

HasValue returns a boolean if a field has been set.

### SetValueNil

`func (o *UsageTimeSeriesObject) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *UsageTimeSeriesObject) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


