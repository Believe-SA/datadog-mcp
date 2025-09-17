# EventsTimeseriesQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | [**EventsCompute**](EventsCompute.md) |  | 
**DataSource** | [**EventsDataSource**](EventsDataSource.md) |  | [default to LOGS]
**GroupBy** | Pointer to [**[]EventsGroupBy**](EventsGroupBy.md) | The list of facets on which to split results. | [optional] 
**Indexes** | Pointer to **[]string** | The indexes in which to search. | [optional] 
**Name** | Pointer to **string** | The variable name for use in formulas. | [optional] 
**Search** | Pointer to [**EventsSearch**](EventsSearch.md) |  | [optional] 

## Methods

### NewEventsTimeseriesQuery

`func NewEventsTimeseriesQuery(compute EventsCompute, dataSource EventsDataSource, ) *EventsTimeseriesQuery`

NewEventsTimeseriesQuery instantiates a new EventsTimeseriesQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsTimeseriesQueryWithDefaults

`func NewEventsTimeseriesQueryWithDefaults() *EventsTimeseriesQuery`

NewEventsTimeseriesQueryWithDefaults instantiates a new EventsTimeseriesQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *EventsTimeseriesQuery) GetCompute() EventsCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *EventsTimeseriesQuery) GetComputeOk() (*EventsCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *EventsTimeseriesQuery) SetCompute(v EventsCompute)`

SetCompute sets Compute field to given value.


### GetDataSource

`func (o *EventsTimeseriesQuery) GetDataSource() EventsDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *EventsTimeseriesQuery) GetDataSourceOk() (*EventsDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *EventsTimeseriesQuery) SetDataSource(v EventsDataSource)`

SetDataSource sets DataSource field to given value.


### GetGroupBy

`func (o *EventsTimeseriesQuery) GetGroupBy() []EventsGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *EventsTimeseriesQuery) GetGroupByOk() (*[]EventsGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *EventsTimeseriesQuery) SetGroupBy(v []EventsGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *EventsTimeseriesQuery) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetIndexes

`func (o *EventsTimeseriesQuery) GetIndexes() []string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *EventsTimeseriesQuery) GetIndexesOk() (*[]string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *EventsTimeseriesQuery) SetIndexes(v []string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *EventsTimeseriesQuery) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetName

`func (o *EventsTimeseriesQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EventsTimeseriesQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EventsTimeseriesQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EventsTimeseriesQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSearch

`func (o *EventsTimeseriesQuery) GetSearch() EventsSearch`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *EventsTimeseriesQuery) GetSearchOk() (*EventsSearch, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *EventsTimeseriesQuery) SetSearch(v EventsSearch)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *EventsTimeseriesQuery) HasSearch() bool`

HasSearch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


