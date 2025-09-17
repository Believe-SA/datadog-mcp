# RUMCompute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | [**RUMAggregationFunction**](RUMAggregationFunction.md) |  | 
**Interval** | Pointer to **string** | The time buckets&#39; size (only used for type&#x3D;timeseries) Defaults to a resolution of 150 points. | [optional] 
**Metric** | Pointer to **string** | The metric to use. | [optional] 
**Type** | Pointer to [**RUMComputeType**](RUMComputeType.md) |  | [optional] [default to TOTAL]

## Methods

### NewRUMCompute

`func NewRUMCompute(aggregation RUMAggregationFunction, ) *RUMCompute`

NewRUMCompute instantiates a new RUMCompute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMComputeWithDefaults

`func NewRUMComputeWithDefaults() *RUMCompute`

NewRUMComputeWithDefaults instantiates a new RUMCompute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *RUMCompute) GetAggregation() RUMAggregationFunction`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *RUMCompute) GetAggregationOk() (*RUMAggregationFunction, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *RUMCompute) SetAggregation(v RUMAggregationFunction)`

SetAggregation sets Aggregation field to given value.


### GetInterval

`func (o *RUMCompute) GetInterval() string`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *RUMCompute) GetIntervalOk() (*string, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *RUMCompute) SetInterval(v string)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *RUMCompute) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetMetric

`func (o *RUMCompute) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *RUMCompute) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *RUMCompute) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *RUMCompute) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetType

`func (o *RUMCompute) GetType() RUMComputeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMCompute) GetTypeOk() (*RUMComputeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMCompute) SetType(v RUMComputeType)`

SetType sets Type field to given value.

### HasType

`func (o *RUMCompute) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


