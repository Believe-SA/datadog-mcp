# EventsGroupBySort

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | [**EventsAggregation**](EventsAggregation.md) |  | [default to COUNT]
**Metric** | Pointer to **string** | The metric&#39;s calculated value which should be used to define the sort order of a query&#39;s results. | [optional] 
**Order** | Pointer to [**QuerySortOrder**](QuerySortOrder.md) |  | [optional] [default to DESC]
**Type** | Pointer to [**EventsSortType**](EventsSortType.md) |  | [optional] 

## Methods

### NewEventsGroupBySort

`func NewEventsGroupBySort(aggregation EventsAggregation, ) *EventsGroupBySort`

NewEventsGroupBySort instantiates a new EventsGroupBySort object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsGroupBySortWithDefaults

`func NewEventsGroupBySortWithDefaults() *EventsGroupBySort`

NewEventsGroupBySortWithDefaults instantiates a new EventsGroupBySort object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *EventsGroupBySort) GetAggregation() EventsAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *EventsGroupBySort) GetAggregationOk() (*EventsAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *EventsGroupBySort) SetAggregation(v EventsAggregation)`

SetAggregation sets Aggregation field to given value.


### GetMetric

`func (o *EventsGroupBySort) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *EventsGroupBySort) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *EventsGroupBySort) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *EventsGroupBySort) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetOrder

`func (o *EventsGroupBySort) GetOrder() QuerySortOrder`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *EventsGroupBySort) GetOrderOk() (*QuerySortOrder, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *EventsGroupBySort) SetOrder(v QuerySortOrder)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *EventsGroupBySort) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetType

`func (o *EventsGroupBySort) GetType() EventsSortType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventsGroupBySort) GetTypeOk() (*EventsSortType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventsGroupBySort) SetType(v EventsSortType)`

SetType sets Type field to given value.

### HasType

`func (o *EventsGroupBySort) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


