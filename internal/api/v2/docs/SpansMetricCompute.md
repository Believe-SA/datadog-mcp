# SpansMetricCompute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationType** | [**SpansMetricComputeAggregationType**](SpansMetricComputeAggregationType.md) |  | 
**IncludePercentiles** | Pointer to **bool** | Toggle to include or exclude percentile aggregations for distribution metrics. Only present when the &#x60;aggregation_type&#x60; is &#x60;distribution&#x60;. | [optional] 
**Path** | Pointer to **string** | The path to the value the span-based metric will aggregate on (only used if the aggregation type is a \&quot;distribution\&quot;). | [optional] 

## Methods

### NewSpansMetricCompute

`func NewSpansMetricCompute(aggregationType SpansMetricComputeAggregationType, ) *SpansMetricCompute`

NewSpansMetricCompute instantiates a new SpansMetricCompute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricComputeWithDefaults

`func NewSpansMetricComputeWithDefaults() *SpansMetricCompute`

NewSpansMetricComputeWithDefaults instantiates a new SpansMetricCompute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationType

`func (o *SpansMetricCompute) GetAggregationType() SpansMetricComputeAggregationType`

GetAggregationType returns the AggregationType field if non-nil, zero value otherwise.

### GetAggregationTypeOk

`func (o *SpansMetricCompute) GetAggregationTypeOk() (*SpansMetricComputeAggregationType, bool)`

GetAggregationTypeOk returns a tuple with the AggregationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationType

`func (o *SpansMetricCompute) SetAggregationType(v SpansMetricComputeAggregationType)`

SetAggregationType sets AggregationType field to given value.


### GetIncludePercentiles

`func (o *SpansMetricCompute) GetIncludePercentiles() bool`

GetIncludePercentiles returns the IncludePercentiles field if non-nil, zero value otherwise.

### GetIncludePercentilesOk

`func (o *SpansMetricCompute) GetIncludePercentilesOk() (*bool, bool)`

GetIncludePercentilesOk returns a tuple with the IncludePercentiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludePercentiles

`func (o *SpansMetricCompute) SetIncludePercentiles(v bool)`

SetIncludePercentiles sets IncludePercentiles field to given value.

### HasIncludePercentiles

`func (o *SpansMetricCompute) HasIncludePercentiles() bool`

HasIncludePercentiles returns a boolean if a field has been set.

### GetPath

`func (o *SpansMetricCompute) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *SpansMetricCompute) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *SpansMetricCompute) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *SpansMetricCompute) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


