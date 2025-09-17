# HistoricalJobQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**SecurityMonitoringRuleQueryAggregation**](SecurityMonitoringRuleQueryAggregation.md) |  | [optional] 
**DataSource** | Pointer to [**SecurityMonitoringStandardDataSource**](SecurityMonitoringStandardDataSource.md) |  | [optional] [default to LOGS]
**DistinctFields** | Pointer to **[]string** | Field for which the cardinality is measured. Sent as an array. | [optional] 
**GroupByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**HasOptionalGroupByFields** | Pointer to **bool** | When false, events without a group-by value are ignored by the query. When true, events with missing group-by fields are processed with &#x60;N/A&#x60;, replacing the missing values. | [optional] [readonly] 
**Metrics** | Pointer to **[]string** | Group of target fields to aggregate over when using the sum, max, geo data, or new value aggregations. The sum, max, and geo data aggregations only accept one value in this list, whereas the new value aggregation accepts up to five values. | [optional] 
**Name** | Pointer to **string** | Name of the query. | [optional] 
**Query** | Pointer to **string** | Query to run on logs. | [optional] 

## Methods

### NewHistoricalJobQuery

`func NewHistoricalJobQuery() *HistoricalJobQuery`

NewHistoricalJobQuery instantiates a new HistoricalJobQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHistoricalJobQueryWithDefaults

`func NewHistoricalJobQueryWithDefaults() *HistoricalJobQuery`

NewHistoricalJobQueryWithDefaults instantiates a new HistoricalJobQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *HistoricalJobQuery) GetAggregation() SecurityMonitoringRuleQueryAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *HistoricalJobQuery) GetAggregationOk() (*SecurityMonitoringRuleQueryAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *HistoricalJobQuery) SetAggregation(v SecurityMonitoringRuleQueryAggregation)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *HistoricalJobQuery) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetDataSource

`func (o *HistoricalJobQuery) GetDataSource() SecurityMonitoringStandardDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *HistoricalJobQuery) GetDataSourceOk() (*SecurityMonitoringStandardDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *HistoricalJobQuery) SetDataSource(v SecurityMonitoringStandardDataSource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *HistoricalJobQuery) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.

### GetDistinctFields

`func (o *HistoricalJobQuery) GetDistinctFields() []string`

GetDistinctFields returns the DistinctFields field if non-nil, zero value otherwise.

### GetDistinctFieldsOk

`func (o *HistoricalJobQuery) GetDistinctFieldsOk() (*[]string, bool)`

GetDistinctFieldsOk returns a tuple with the DistinctFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistinctFields

`func (o *HistoricalJobQuery) SetDistinctFields(v []string)`

SetDistinctFields sets DistinctFields field to given value.

### HasDistinctFields

`func (o *HistoricalJobQuery) HasDistinctFields() bool`

HasDistinctFields returns a boolean if a field has been set.

### GetGroupByFields

`func (o *HistoricalJobQuery) GetGroupByFields() []string`

GetGroupByFields returns the GroupByFields field if non-nil, zero value otherwise.

### GetGroupByFieldsOk

`func (o *HistoricalJobQuery) GetGroupByFieldsOk() (*[]string, bool)`

GetGroupByFieldsOk returns a tuple with the GroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupByFields

`func (o *HistoricalJobQuery) SetGroupByFields(v []string)`

SetGroupByFields sets GroupByFields field to given value.

### HasGroupByFields

`func (o *HistoricalJobQuery) HasGroupByFields() bool`

HasGroupByFields returns a boolean if a field has been set.

### GetHasOptionalGroupByFields

`func (o *HistoricalJobQuery) GetHasOptionalGroupByFields() bool`

GetHasOptionalGroupByFields returns the HasOptionalGroupByFields field if non-nil, zero value otherwise.

### GetHasOptionalGroupByFieldsOk

`func (o *HistoricalJobQuery) GetHasOptionalGroupByFieldsOk() (*bool, bool)`

GetHasOptionalGroupByFieldsOk returns a tuple with the HasOptionalGroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasOptionalGroupByFields

`func (o *HistoricalJobQuery) SetHasOptionalGroupByFields(v bool)`

SetHasOptionalGroupByFields sets HasOptionalGroupByFields field to given value.

### HasHasOptionalGroupByFields

`func (o *HistoricalJobQuery) HasHasOptionalGroupByFields() bool`

HasHasOptionalGroupByFields returns a boolean if a field has been set.

### GetMetrics

`func (o *HistoricalJobQuery) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *HistoricalJobQuery) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *HistoricalJobQuery) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *HistoricalJobQuery) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetName

`func (o *HistoricalJobQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HistoricalJobQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HistoricalJobQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HistoricalJobQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *HistoricalJobQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *HistoricalJobQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *HistoricalJobQuery) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *HistoricalJobQuery) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


