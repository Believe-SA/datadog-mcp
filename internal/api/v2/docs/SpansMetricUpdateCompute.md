# SpansMetricUpdateCompute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IncludePercentiles** | Pointer to **bool** | Toggle to include or exclude percentile aggregations for distribution metrics. Only present when the &#x60;aggregation_type&#x60; is &#x60;distribution&#x60;. | [optional] 

## Methods

### NewSpansMetricUpdateCompute

`func NewSpansMetricUpdateCompute() *SpansMetricUpdateCompute`

NewSpansMetricUpdateCompute instantiates a new SpansMetricUpdateCompute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricUpdateComputeWithDefaults

`func NewSpansMetricUpdateComputeWithDefaults() *SpansMetricUpdateCompute`

NewSpansMetricUpdateComputeWithDefaults instantiates a new SpansMetricUpdateCompute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncludePercentiles

`func (o *SpansMetricUpdateCompute) GetIncludePercentiles() bool`

GetIncludePercentiles returns the IncludePercentiles field if non-nil, zero value otherwise.

### GetIncludePercentilesOk

`func (o *SpansMetricUpdateCompute) GetIncludePercentilesOk() (*bool, bool)`

GetIncludePercentilesOk returns a tuple with the IncludePercentiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludePercentiles

`func (o *SpansMetricUpdateCompute) SetIncludePercentiles(v bool)`

SetIncludePercentiles sets IncludePercentiles field to given value.

### HasIncludePercentiles

`func (o *SpansMetricUpdateCompute) HasIncludePercentiles() bool`

HasIncludePercentiles returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


