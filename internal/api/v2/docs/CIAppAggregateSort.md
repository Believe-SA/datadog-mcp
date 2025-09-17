# CIAppAggregateSort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**CIAppAggregationFunction**](CIAppAggregationFunction.md) |  | [optional] 
**Metric** | Pointer to **string** | The metric to sort by (only used for &#x60;type&#x3D;measure&#x60;). | [optional] 
**Order** | Pointer to [**CIAppSortOrder**](CIAppSortOrder.md) |  | [optional] 
**Type** | Pointer to [**CIAppAggregateSortType**](CIAppAggregateSortType.md) |  | [optional] [default to ALPHABETICAL]

## Methods

### NewCIAppAggregateSort

`func NewCIAppAggregateSort() *CIAppAggregateSort`

NewCIAppAggregateSort instantiates a new CIAppAggregateSort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppAggregateSortWithDefaults

`func NewCIAppAggregateSortWithDefaults() *CIAppAggregateSort`

NewCIAppAggregateSortWithDefaults instantiates a new CIAppAggregateSort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *CIAppAggregateSort) GetAggregation() CIAppAggregationFunction`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *CIAppAggregateSort) GetAggregationOk() (*CIAppAggregationFunction, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *CIAppAggregateSort) SetAggregation(v CIAppAggregationFunction)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *CIAppAggregateSort) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetMetric

`func (o *CIAppAggregateSort) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *CIAppAggregateSort) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *CIAppAggregateSort) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *CIAppAggregateSort) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetOrder

`func (o *CIAppAggregateSort) GetOrder() CIAppSortOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *CIAppAggregateSort) GetOrderOk() (*CIAppSortOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *CIAppAggregateSort) SetOrder(v CIAppSortOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *CIAppAggregateSort) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetType

`func (o *CIAppAggregateSort) GetType() CIAppAggregateSortType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CIAppAggregateSort) GetTypeOk() (*CIAppAggregateSortType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CIAppAggregateSort) SetType(v CIAppAggregateSortType)`

SetType sets Type field to given value.

### HasType

`func (o *CIAppAggregateSort) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


