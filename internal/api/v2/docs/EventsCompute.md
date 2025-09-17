# EventsCompute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | [**EventsAggregation**](EventsAggregation.md) |  | [default to COUNT]
**Interval** | Pointer to **int64** | Interval for compute in milliseconds. | [optional] 
**Metric** | Pointer to **string** | The \&quot;measure\&quot; attribute on which to perform the computation. | [optional] 

## Methods

### NewEventsCompute

`func NewEventsCompute(aggregation EventsAggregation, ) *EventsCompute`

NewEventsCompute instantiates a new EventsCompute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsComputeWithDefaults

`func NewEventsComputeWithDefaults() *EventsCompute`

NewEventsComputeWithDefaults instantiates a new EventsCompute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *EventsCompute) GetAggregation() EventsAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *EventsCompute) GetAggregationOk() (*EventsAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *EventsCompute) SetAggregation(v EventsAggregation)`

SetAggregation sets Aggregation field to given value.


### GetInterval

`func (o *EventsCompute) GetInterval() int64`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EventsCompute) GetIntervalOk() (*int64, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EventsCompute) SetInterval(v int64)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EventsCompute) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetMetric

`func (o *EventsCompute) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *EventsCompute) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *EventsCompute) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *EventsCompute) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


