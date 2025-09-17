# SecurityMonitoringStandardRuleQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**SecurityMonitoringRuleQueryAggregation**](SecurityMonitoringRuleQueryAggregation.md) |  | [optional] 
**CustomQueryExtension** | Pointer to **string** | Query extension to append to the logs query. | [optional] 
**DataSource** | Pointer to [**SecurityMonitoringStandardDataSource**](SecurityMonitoringStandardDataSource.md) |  | [optional] [default to LOGS]
**DistinctFields** | Pointer to **[]string** | Field for which the cardinality is measured. Sent as an array. | [optional] 
**GroupByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**HasOptionalGroupByFields** | Pointer to **bool** | When false, events without a group-by value are ignored by the rule. When true, events with missing group-by fields are processed with &#x60;N/A&#x60;, replacing the missing values. | [optional] [readonly] 
**Index** | Pointer to **string** | **This field is currently unstable and might be removed in a minor version upgrade.** The index to run the query on, if the &#x60;dataSource&#x60; is &#x60;logs&#x60;. Only used for scheduled rules - in other words, when the &#x60;schedulingOptions&#x60; field is present in the rule payload. | [optional] 
**Metric** | Pointer to **string** | (Deprecated) The target field to aggregate over when using the sum or max aggregations. &#x60;metrics&#x60; field should be used instead. | [optional] 
**Metrics** | Pointer to **[]string** | Group of target fields to aggregate over when using the sum, max, geo data, or new value aggregations. The sum, max, and geo data aggregations only accept one value in this list, whereas the new value aggregation accepts up to five values. | [optional] 
**Name** | Pointer to **string** | Name of the query. | [optional] 
**Query** | Pointer to **string** | Query to run on logs. | [optional] 

## Methods

### NewSecurityMonitoringStandardRuleQuery

`func NewSecurityMonitoringStandardRuleQuery() *SecurityMonitoringStandardRuleQuery`

NewSecurityMonitoringStandardRuleQuery instantiates a new SecurityMonitoringStandardRuleQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringStandardRuleQueryWithDefaults

`func NewSecurityMonitoringStandardRuleQueryWithDefaults() *SecurityMonitoringStandardRuleQuery`

NewSecurityMonitoringStandardRuleQueryWithDefaults instantiates a new SecurityMonitoringStandardRuleQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *SecurityMonitoringStandardRuleQuery) GetAggregation() SecurityMonitoringRuleQueryAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *SecurityMonitoringStandardRuleQuery) GetAggregationOk() (*SecurityMonitoringRuleQueryAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *SecurityMonitoringStandardRuleQuery) SetAggregation(v SecurityMonitoringRuleQueryAggregation)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *SecurityMonitoringStandardRuleQuery) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetCustomQueryExtension

`func (o *SecurityMonitoringStandardRuleQuery) GetCustomQueryExtension() string`

GetCustomQueryExtension returns the CustomQueryExtension field if non-nil, zero value otherwise.

### GetCustomQueryExtensionOk

`func (o *SecurityMonitoringStandardRuleQuery) GetCustomQueryExtensionOk() (*string, bool)`

GetCustomQueryExtensionOk returns a tuple with the CustomQueryExtension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomQueryExtension

`func (o *SecurityMonitoringStandardRuleQuery) SetCustomQueryExtension(v string)`

SetCustomQueryExtension sets CustomQueryExtension field to given value.

### HasCustomQueryExtension

`func (o *SecurityMonitoringStandardRuleQuery) HasCustomQueryExtension() bool`

HasCustomQueryExtension returns a boolean if a field has been set.

### GetDataSource

`func (o *SecurityMonitoringStandardRuleQuery) GetDataSource() SecurityMonitoringStandardDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *SecurityMonitoringStandardRuleQuery) GetDataSourceOk() (*SecurityMonitoringStandardDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *SecurityMonitoringStandardRuleQuery) SetDataSource(v SecurityMonitoringStandardDataSource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *SecurityMonitoringStandardRuleQuery) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.

### GetDistinctFields

`func (o *SecurityMonitoringStandardRuleQuery) GetDistinctFields() []string`

GetDistinctFields returns the DistinctFields field if non-nil, zero value otherwise.

### GetDistinctFieldsOk

`func (o *SecurityMonitoringStandardRuleQuery) GetDistinctFieldsOk() (*[]string, bool)`

GetDistinctFieldsOk returns a tuple with the DistinctFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistinctFields

`func (o *SecurityMonitoringStandardRuleQuery) SetDistinctFields(v []string)`

SetDistinctFields sets DistinctFields field to given value.

### HasDistinctFields

`func (o *SecurityMonitoringStandardRuleQuery) HasDistinctFields() bool`

HasDistinctFields returns a boolean if a field has been set.

### GetGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) GetGroupByFields() []string`

GetGroupByFields returns the GroupByFields field if non-nil, zero value otherwise.

### GetGroupByFieldsOk

`func (o *SecurityMonitoringStandardRuleQuery) GetGroupByFieldsOk() (*[]string, bool)`

GetGroupByFieldsOk returns a tuple with the GroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) SetGroupByFields(v []string)`

SetGroupByFields sets GroupByFields field to given value.

### HasGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) HasGroupByFields() bool`

HasGroupByFields returns a boolean if a field has been set.

### GetHasOptionalGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) GetHasOptionalGroupByFields() bool`

GetHasOptionalGroupByFields returns the HasOptionalGroupByFields field if non-nil, zero value otherwise.

### GetHasOptionalGroupByFieldsOk

`func (o *SecurityMonitoringStandardRuleQuery) GetHasOptionalGroupByFieldsOk() (*bool, bool)`

GetHasOptionalGroupByFieldsOk returns a tuple with the HasOptionalGroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasOptionalGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) SetHasOptionalGroupByFields(v bool)`

SetHasOptionalGroupByFields sets HasOptionalGroupByFields field to given value.

### HasHasOptionalGroupByFields

`func (o *SecurityMonitoringStandardRuleQuery) HasHasOptionalGroupByFields() bool`

HasHasOptionalGroupByFields returns a boolean if a field has been set.

### GetIndex

`func (o *SecurityMonitoringStandardRuleQuery) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *SecurityMonitoringStandardRuleQuery) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *SecurityMonitoringStandardRuleQuery) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *SecurityMonitoringStandardRuleQuery) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetMetric

`func (o *SecurityMonitoringStandardRuleQuery) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *SecurityMonitoringStandardRuleQuery) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *SecurityMonitoringStandardRuleQuery) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *SecurityMonitoringStandardRuleQuery) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetMetrics

`func (o *SecurityMonitoringStandardRuleQuery) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SecurityMonitoringStandardRuleQuery) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SecurityMonitoringStandardRuleQuery) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *SecurityMonitoringStandardRuleQuery) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringStandardRuleQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringStandardRuleQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringStandardRuleQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringStandardRuleQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *SecurityMonitoringStandardRuleQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SecurityMonitoringStandardRuleQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SecurityMonitoringStandardRuleQuery) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SecurityMonitoringStandardRuleQuery) HasQuery() bool`

HasQuery returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


