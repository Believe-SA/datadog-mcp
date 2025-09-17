# TimeseriesQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataSource** | [**EventsDataSource**](EventsDataSource.md) |  | [default to LOGS]
**Name** | Pointer to **string** | The variable name for use in formulas. | [optional] 
**Query** | **string** | A classic metrics query string. | 
**Compute** | [**EventsCompute**](EventsCompute.md) |  | 
**GroupBy** | Pointer to [**[]EventsGroupBy**](EventsGroupBy.md) | The list of facets on which to split results. | [optional] 
**Indexes** | Pointer to **[]string** | The indexes in which to search. | [optional] 
**Search** | Pointer to [**EventsSearch**](EventsSearch.md) |  | [optional] 

## Methods

### NewTimeseriesQuery

`func NewTimeseriesQuery(dataSource EventsDataSource, query string, compute EventsCompute, ) *TimeseriesQuery`

NewTimeseriesQuery instantiates a new TimeseriesQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesQueryWithDefaults

`func NewTimeseriesQueryWithDefaults() *TimeseriesQuery`

NewTimeseriesQueryWithDefaults instantiates a new TimeseriesQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataSource

`func (o *TimeseriesQuery) GetDataSource() EventsDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *TimeseriesQuery) GetDataSourceOk() (*EventsDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *TimeseriesQuery) SetDataSource(v EventsDataSource)`

SetDataSource sets DataSource field to given value.


### GetName

`func (o *TimeseriesQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TimeseriesQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TimeseriesQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TimeseriesQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *TimeseriesQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *TimeseriesQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *TimeseriesQuery) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetCompute

`func (o *TimeseriesQuery) GetCompute() EventsCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *TimeseriesQuery) GetComputeOk() (*EventsCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *TimeseriesQuery) SetCompute(v EventsCompute)`

SetCompute sets Compute field to given value.


### GetGroupBy

`func (o *TimeseriesQuery) GetGroupBy() []EventsGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *TimeseriesQuery) GetGroupByOk() (*[]EventsGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *TimeseriesQuery) SetGroupBy(v []EventsGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *TimeseriesQuery) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetIndexes

`func (o *TimeseriesQuery) GetIndexes() []string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *TimeseriesQuery) GetIndexesOk() (*[]string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *TimeseriesQuery) SetIndexes(v []string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *TimeseriesQuery) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetSearch

`func (o *TimeseriesQuery) GetSearch() EventsSearch`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *TimeseriesQuery) GetSearchOk() (*EventsSearch, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *TimeseriesQuery) SetSearch(v EventsSearch)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *TimeseriesQuery) HasSearch() bool`

HasSearch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


