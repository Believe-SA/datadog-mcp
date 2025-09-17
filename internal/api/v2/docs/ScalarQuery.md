# ScalarQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregator** | [**MetricsAggregator**](MetricsAggregator.md) |  | [default to AVG]
**DataSource** | [**EventsDataSource**](EventsDataSource.md) |  | [default to LOGS]
**Name** | Pointer to **string** | The variable name for use in formulas. | [optional] 
**Query** | **string** | A classic metrics query string. | 
**Compute** | [**EventsCompute**](EventsCompute.md) |  | 
**GroupBy** | Pointer to [**[]EventsGroupBy**](EventsGroupBy.md) | The list of facets on which to split results. | [optional] 
**Indexes** | Pointer to **[]string** | The indexes in which to search. | [optional] 
**Search** | Pointer to [**EventsSearch**](EventsSearch.md) |  | [optional] 

## Methods

### NewScalarQuery

`func NewScalarQuery(aggregator MetricsAggregator, dataSource EventsDataSource, query string, compute EventsCompute, ) *ScalarQuery`

NewScalarQuery instantiates a new ScalarQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarQueryWithDefaults

`func NewScalarQueryWithDefaults() *ScalarQuery`

NewScalarQueryWithDefaults instantiates a new ScalarQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregator

`func (o *ScalarQuery) GetAggregator() MetricsAggregator`

GetAggregator returns the Aggregator field if non-nil, zero value otherwise.

### GetAggregatorOk

`func (o *ScalarQuery) GetAggregatorOk() (*MetricsAggregator, bool)`

GetAggregatorOk returns a tuple with the Aggregator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregator

`func (o *ScalarQuery) SetAggregator(v MetricsAggregator)`

SetAggregator sets Aggregator field to given value.


### GetDataSource

`func (o *ScalarQuery) GetDataSource() EventsDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ScalarQuery) GetDataSourceOk() (*EventsDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ScalarQuery) SetDataSource(v EventsDataSource)`

SetDataSource sets DataSource field to given value.


### GetName

`func (o *ScalarQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScalarQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScalarQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ScalarQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *ScalarQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *ScalarQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *ScalarQuery) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetCompute

`func (o *ScalarQuery) GetCompute() EventsCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *ScalarQuery) GetComputeOk() (*EventsCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *ScalarQuery) SetCompute(v EventsCompute)`

SetCompute sets Compute field to given value.


### GetGroupBy

`func (o *ScalarQuery) GetGroupBy() []EventsGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ScalarQuery) GetGroupByOk() (*[]EventsGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ScalarQuery) SetGroupBy(v []EventsGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ScalarQuery) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetIndexes

`func (o *ScalarQuery) GetIndexes() []string`

GetIndexes returns the Indexes field if non-nil, zero value otherwise.

### GetIndexesOk

`func (o *ScalarQuery) GetIndexesOk() (*[]string, bool)`

GetIndexesOk returns a tuple with the Indexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexes

`func (o *ScalarQuery) SetIndexes(v []string)`

SetIndexes sets Indexes field to given value.

### HasIndexes

`func (o *ScalarQuery) HasIndexes() bool`

HasIndexes returns a boolean if a field has been set.

### GetSearch

`func (o *ScalarQuery) GetSearch() EventsSearch`

GetSearch returns the Search field if non-nil, zero value otherwise.

### GetSearchOk

`func (o *ScalarQuery) GetSearchOk() (*EventsSearch, bool)`

GetSearchOk returns a tuple with the Search field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearch

`func (o *ScalarQuery) SetSearch(v EventsSearch)`

SetSearch sets Search field to given value.

### HasSearch

`func (o *ScalarQuery) HasSearch() bool`

HasSearch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


