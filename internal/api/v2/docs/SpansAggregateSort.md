# SpansAggregateSort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**SpansAggregationFunction**](SpansAggregationFunction.md) |  | [optional] 
**Metric** | Pointer to **string** | The metric to sort by (only used for &#x60;type&#x3D;measure&#x60;). | [optional] 
**Order** | Pointer to [**SpansSortOrder**](SpansSortOrder.md) |  | [optional] 
**Type** | Pointer to [**SpansAggregateSortType**](SpansAggregateSortType.md) |  | [optional] [default to ALPHABETICAL]

## Methods

### NewSpansAggregateSort

`func NewSpansAggregateSort() *SpansAggregateSort`

NewSpansAggregateSort instantiates a new SpansAggregateSort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateSortWithDefaults

`func NewSpansAggregateSortWithDefaults() *SpansAggregateSort`

NewSpansAggregateSortWithDefaults instantiates a new SpansAggregateSort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *SpansAggregateSort) GetAggregation() SpansAggregationFunction`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *SpansAggregateSort) GetAggregationOk() (*SpansAggregationFunction, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *SpansAggregateSort) SetAggregation(v SpansAggregationFunction)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *SpansAggregateSort) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetMetric

`func (o *SpansAggregateSort) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *SpansAggregateSort) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *SpansAggregateSort) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *SpansAggregateSort) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetOrder

`func (o *SpansAggregateSort) GetOrder() SpansSortOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *SpansAggregateSort) GetOrderOk() (*SpansSortOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *SpansAggregateSort) SetOrder(v SpansSortOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *SpansAggregateSort) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetType

`func (o *SpansAggregateSort) GetType() SpansAggregateSortType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansAggregateSort) GetTypeOk() (*SpansAggregateSortType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansAggregateSort) SetType(v SpansAggregateSortType)`

SetType sets Type field to given value.

### HasType

`func (o *SpansAggregateSort) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


