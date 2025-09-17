# RumMetricResponseCompute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationType** | Pointer to [**RumMetricComputeAggregationType**](RumMetricComputeAggregationType.md) |  | [optional] 
**IncludePercentiles** | Pointer to **bool** | Toggle to include or exclude percentile aggregations for distribution metrics. Only present when &#x60;aggregation_type&#x60; is &#x60;distribution&#x60;. | [optional] 
**Path** | Pointer to **string** | The path to the value the rum-based metric will aggregate on. Only present when &#x60;aggregation_type&#x60; is &#x60;distribution&#x60;. | [optional] 

## Methods

### NewRumMetricResponseCompute

`func NewRumMetricResponseCompute() *RumMetricResponseCompute`

NewRumMetricResponseCompute instantiates a new RumMetricResponseCompute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricResponseComputeWithDefaults

`func NewRumMetricResponseComputeWithDefaults() *RumMetricResponseCompute`

NewRumMetricResponseComputeWithDefaults instantiates a new RumMetricResponseCompute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationType

`func (o *RumMetricResponseCompute) GetAggregationType() RumMetricComputeAggregationType`

GetAggregationType returns the AggregationType field if non-nil, zero value otherwise.

### GetAggregationTypeOk

`func (o *RumMetricResponseCompute) GetAggregationTypeOk() (*RumMetricComputeAggregationType, bool)`

GetAggregationTypeOk returns a tuple with the AggregationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationType

`func (o *RumMetricResponseCompute) SetAggregationType(v RumMetricComputeAggregationType)`

SetAggregationType sets AggregationType field to given value.

### HasAggregationType

`func (o *RumMetricResponseCompute) HasAggregationType() bool`

HasAggregationType returns a boolean if a field has been set.

### GetIncludePercentiles

`func (o *RumMetricResponseCompute) GetIncludePercentiles() bool`

GetIncludePercentiles returns the IncludePercentiles field if non-nil, zero value otherwise.

### GetIncludePercentilesOk

`func (o *RumMetricResponseCompute) GetIncludePercentilesOk() (*bool, bool)`

GetIncludePercentilesOk returns a tuple with the IncludePercentiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludePercentiles

`func (o *RumMetricResponseCompute) SetIncludePercentiles(v bool)`

SetIncludePercentiles sets IncludePercentiles field to given value.

### HasIncludePercentiles

`func (o *RumMetricResponseCompute) HasIncludePercentiles() bool`

HasIncludePercentiles returns a boolean if a field has been set.

### GetPath

`func (o *RumMetricResponseCompute) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *RumMetricResponseCompute) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *RumMetricResponseCompute) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *RumMetricResponseCompute) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


