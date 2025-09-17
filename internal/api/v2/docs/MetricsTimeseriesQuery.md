# MetricsTimeseriesQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataSource** | [**MetricsDataSource**](MetricsDataSource.md) |  | [default to METRICS]
**Name** | Pointer to **string** | The variable name for use in formulas. | [optional] 
**Query** | **string** | A classic metrics query string. | 

## Methods

### NewMetricsTimeseriesQuery

`func NewMetricsTimeseriesQuery(dataSource MetricsDataSource, query string, ) *MetricsTimeseriesQuery`

NewMetricsTimeseriesQuery instantiates a new MetricsTimeseriesQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricsTimeseriesQueryWithDefaults

`func NewMetricsTimeseriesQueryWithDefaults() *MetricsTimeseriesQuery`

NewMetricsTimeseriesQueryWithDefaults instantiates a new MetricsTimeseriesQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataSource

`func (o *MetricsTimeseriesQuery) GetDataSource() MetricsDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *MetricsTimeseriesQuery) GetDataSourceOk() (*MetricsDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *MetricsTimeseriesQuery) SetDataSource(v MetricsDataSource)`

SetDataSource sets DataSource field to given value.


### GetName

`func (o *MetricsTimeseriesQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MetricsTimeseriesQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MetricsTimeseriesQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MetricsTimeseriesQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *MetricsTimeseriesQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *MetricsTimeseriesQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *MetricsTimeseriesQuery) SetQuery(v string)`

SetQuery sets Query field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


