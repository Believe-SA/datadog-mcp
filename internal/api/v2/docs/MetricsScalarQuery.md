# MetricsScalarQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregator** | [**MetricsAggregator**](MetricsAggregator.md) |  | [default to AVG]
**DataSource** | [**MetricsDataSource**](MetricsDataSource.md) |  | [default to METRICS]
**Name** | Pointer to **string** | The variable name for use in formulas. | [optional] 
**Query** | **string** | A classic metrics query string. | 

## Methods

### NewMetricsScalarQuery

`func NewMetricsScalarQuery(aggregator MetricsAggregator, dataSource MetricsDataSource, query string, ) *MetricsScalarQuery`

NewMetricsScalarQuery instantiates a new MetricsScalarQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricsScalarQueryWithDefaults

`func NewMetricsScalarQueryWithDefaults() *MetricsScalarQuery`

NewMetricsScalarQueryWithDefaults instantiates a new MetricsScalarQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregator

`func (o *MetricsScalarQuery) GetAggregator() MetricsAggregator`

GetAggregator returns the Aggregator field if non-nil, zero value otherwise.

### GetAggregatorOk

`func (o *MetricsScalarQuery) GetAggregatorOk() (*MetricsAggregator, bool)`

GetAggregatorOk returns a tuple with the Aggregator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregator

`func (o *MetricsScalarQuery) SetAggregator(v MetricsAggregator)`

SetAggregator sets Aggregator field to given value.


### GetDataSource

`func (o *MetricsScalarQuery) GetDataSource() MetricsDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *MetricsScalarQuery) GetDataSourceOk() (*MetricsDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *MetricsScalarQuery) SetDataSource(v MetricsDataSource)`

SetDataSource sets DataSource field to given value.


### GetName

`func (o *MetricsScalarQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MetricsScalarQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MetricsScalarQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MetricsScalarQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *MetricsScalarQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *MetricsScalarQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *MetricsScalarQuery) SetQuery(v string)`

SetQuery sets Query field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


