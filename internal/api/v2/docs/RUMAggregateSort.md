# RUMAggregateSort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**RUMAggregationFunction**](RUMAggregationFunction.md) |  | [optional] 
**Metric** | Pointer to **string** | The metric to sort by (only used for &#x60;type&#x3D;measure&#x60;). | [optional] 
**Order** | Pointer to [**RUMSortOrder**](RUMSortOrder.md) |  | [optional] 
**Type** | Pointer to [**RUMAggregateSortType**](RUMAggregateSortType.md) |  | [optional] [default to ALPHABETICAL]

## Methods

### NewRUMAggregateSort

`func NewRUMAggregateSort() *RUMAggregateSort`

NewRUMAggregateSort instantiates a new RUMAggregateSort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMAggregateSortWithDefaults

`func NewRUMAggregateSortWithDefaults() *RUMAggregateSort`

NewRUMAggregateSortWithDefaults instantiates a new RUMAggregateSort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *RUMAggregateSort) GetAggregation() RUMAggregationFunction`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *RUMAggregateSort) GetAggregationOk() (*RUMAggregationFunction, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *RUMAggregateSort) SetAggregation(v RUMAggregationFunction)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *RUMAggregateSort) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetMetric

`func (o *RUMAggregateSort) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *RUMAggregateSort) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *RUMAggregateSort) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *RUMAggregateSort) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetOrder

`func (o *RUMAggregateSort) GetOrder() RUMSortOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *RUMAggregateSort) GetOrderOk() (*RUMSortOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *RUMAggregateSort) SetOrder(v RUMSortOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *RUMAggregateSort) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetType

`func (o *RUMAggregateSort) GetType() RUMAggregateSortType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMAggregateSort) GetTypeOk() (*RUMAggregateSortType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMAggregateSort) SetType(v RUMAggregateSortType)`

SetType sets Type field to given value.

### HasType

`func (o *RUMAggregateSort) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


