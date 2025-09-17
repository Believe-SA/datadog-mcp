# EventsGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Facet** | **string** | The facet by which to split groups. | 
**Limit** | Pointer to **int32** | The maximum buckets to return for this group by. Note: at most 10000 buckets are allowed. If grouping by multiple facets, the product of limits must not exceed 10000. | [optional] [default to 10]
**Sort** | Pointer to [**EventsGroupBySort**](EventsGroupBySort.md) |  | [optional] 

## Methods

### NewEventsGroupBy

`func NewEventsGroupBy(facet string, ) *EventsGroupBy`

NewEventsGroupBy instantiates a new EventsGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsGroupByWithDefaults

`func NewEventsGroupByWithDefaults() *EventsGroupBy`

NewEventsGroupByWithDefaults instantiates a new EventsGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFacet

`func (o *EventsGroupBy) GetFacet() string`

GetFacet returns the Facet field if non-nil, zero value otherwise.

### GetFacetOk

`func (o *EventsGroupBy) GetFacetOk() (*string, bool)`

GetFacetOk returns a tuple with the Facet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacet

`func (o *EventsGroupBy) SetFacet(v string)`

SetFacet sets Facet field to given value.


### GetLimit

`func (o *EventsGroupBy) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *EventsGroupBy) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *EventsGroupBy) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *EventsGroupBy) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetSort

`func (o *EventsGroupBy) GetSort() EventsGroupBySort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *EventsGroupBy) GetSortOk() (*EventsGroupBySort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *EventsGroupBy) SetSort(v EventsGroupBySort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *EventsGroupBy) HasSort() bool`

HasSort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


