# SecurityMonitoringRuleQuery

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
**Metrics** | Pointer to **[]string** | Group of target fields to aggregate over. | [optional] 
**Name** | Pointer to **string** | Name of the query. | [optional] 
**Query** | Pointer to **string** | Query to run on logs. | [optional] 
**CorrelatedByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**CorrelatedQueryIndex** | Pointer to **int32** | Index of the rule query used to retrieve the correlated field. | [optional] 
**RuleId** | **string** | Rule ID to match on signals. | 

## Methods

### NewSecurityMonitoringRuleQuery

`func NewSecurityMonitoringRuleQuery(ruleId string, ) *SecurityMonitoringRuleQuery`

NewSecurityMonitoringRuleQuery instantiates a new SecurityMonitoringRuleQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleQueryWithDefaults

`func NewSecurityMonitoringRuleQueryWithDefaults() *SecurityMonitoringRuleQuery`

NewSecurityMonitoringRuleQueryWithDefaults instantiates a new SecurityMonitoringRuleQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *SecurityMonitoringRuleQuery) GetAggregation() SecurityMonitoringRuleQueryAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *SecurityMonitoringRuleQuery) GetAggregationOk() (*SecurityMonitoringRuleQueryAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *SecurityMonitoringRuleQuery) SetAggregation(v SecurityMonitoringRuleQueryAggregation)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *SecurityMonitoringRuleQuery) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetCustomQueryExtension

`func (o *SecurityMonitoringRuleQuery) GetCustomQueryExtension() string`

GetCustomQueryExtension returns the CustomQueryExtension field if non-nil, zero value otherwise.

### GetCustomQueryExtensionOk

`func (o *SecurityMonitoringRuleQuery) GetCustomQueryExtensionOk() (*string, bool)`

GetCustomQueryExtensionOk returns a tuple with the CustomQueryExtension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomQueryExtension

`func (o *SecurityMonitoringRuleQuery) SetCustomQueryExtension(v string)`

SetCustomQueryExtension sets CustomQueryExtension field to given value.

### HasCustomQueryExtension

`func (o *SecurityMonitoringRuleQuery) HasCustomQueryExtension() bool`

HasCustomQueryExtension returns a boolean if a field has been set.

### GetDataSource

`func (o *SecurityMonitoringRuleQuery) GetDataSource() SecurityMonitoringStandardDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *SecurityMonitoringRuleQuery) GetDataSourceOk() (*SecurityMonitoringStandardDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *SecurityMonitoringRuleQuery) SetDataSource(v SecurityMonitoringStandardDataSource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *SecurityMonitoringRuleQuery) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.

### GetDistinctFields

`func (o *SecurityMonitoringRuleQuery) GetDistinctFields() []string`

GetDistinctFields returns the DistinctFields field if non-nil, zero value otherwise.

### GetDistinctFieldsOk

`func (o *SecurityMonitoringRuleQuery) GetDistinctFieldsOk() (*[]string, bool)`

GetDistinctFieldsOk returns a tuple with the DistinctFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistinctFields

`func (o *SecurityMonitoringRuleQuery) SetDistinctFields(v []string)`

SetDistinctFields sets DistinctFields field to given value.

### HasDistinctFields

`func (o *SecurityMonitoringRuleQuery) HasDistinctFields() bool`

HasDistinctFields returns a boolean if a field has been set.

### GetGroupByFields

`func (o *SecurityMonitoringRuleQuery) GetGroupByFields() []string`

GetGroupByFields returns the GroupByFields field if non-nil, zero value otherwise.

### GetGroupByFieldsOk

`func (o *SecurityMonitoringRuleQuery) GetGroupByFieldsOk() (*[]string, bool)`

GetGroupByFieldsOk returns a tuple with the GroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupByFields

`func (o *SecurityMonitoringRuleQuery) SetGroupByFields(v []string)`

SetGroupByFields sets GroupByFields field to given value.

### HasGroupByFields

`func (o *SecurityMonitoringRuleQuery) HasGroupByFields() bool`

HasGroupByFields returns a boolean if a field has been set.

### GetHasOptionalGroupByFields

`func (o *SecurityMonitoringRuleQuery) GetHasOptionalGroupByFields() bool`

GetHasOptionalGroupByFields returns the HasOptionalGroupByFields field if non-nil, zero value otherwise.

### GetHasOptionalGroupByFieldsOk

`func (o *SecurityMonitoringRuleQuery) GetHasOptionalGroupByFieldsOk() (*bool, bool)`

GetHasOptionalGroupByFieldsOk returns a tuple with the HasOptionalGroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasOptionalGroupByFields

`func (o *SecurityMonitoringRuleQuery) SetHasOptionalGroupByFields(v bool)`

SetHasOptionalGroupByFields sets HasOptionalGroupByFields field to given value.

### HasHasOptionalGroupByFields

`func (o *SecurityMonitoringRuleQuery) HasHasOptionalGroupByFields() bool`

HasHasOptionalGroupByFields returns a boolean if a field has been set.

### GetIndex

`func (o *SecurityMonitoringRuleQuery) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *SecurityMonitoringRuleQuery) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *SecurityMonitoringRuleQuery) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *SecurityMonitoringRuleQuery) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetMetric

`func (o *SecurityMonitoringRuleQuery) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *SecurityMonitoringRuleQuery) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *SecurityMonitoringRuleQuery) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *SecurityMonitoringRuleQuery) HasMetric() bool`

HasMetric returns a boolean if a field has been set.

### GetMetrics

`func (o *SecurityMonitoringRuleQuery) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SecurityMonitoringRuleQuery) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SecurityMonitoringRuleQuery) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *SecurityMonitoringRuleQuery) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringRuleQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringRuleQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringRuleQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringRuleQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *SecurityMonitoringRuleQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SecurityMonitoringRuleQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SecurityMonitoringRuleQuery) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *SecurityMonitoringRuleQuery) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetCorrelatedByFields

`func (o *SecurityMonitoringRuleQuery) GetCorrelatedByFields() []string`

GetCorrelatedByFields returns the CorrelatedByFields field if non-nil, zero value otherwise.

### GetCorrelatedByFieldsOk

`func (o *SecurityMonitoringRuleQuery) GetCorrelatedByFieldsOk() (*[]string, bool)`

GetCorrelatedByFieldsOk returns a tuple with the CorrelatedByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedByFields

`func (o *SecurityMonitoringRuleQuery) SetCorrelatedByFields(v []string)`

SetCorrelatedByFields sets CorrelatedByFields field to given value.

### HasCorrelatedByFields

`func (o *SecurityMonitoringRuleQuery) HasCorrelatedByFields() bool`

HasCorrelatedByFields returns a boolean if a field has been set.

### GetCorrelatedQueryIndex

`func (o *SecurityMonitoringRuleQuery) GetCorrelatedQueryIndex() int32`

GetCorrelatedQueryIndex returns the CorrelatedQueryIndex field if non-nil, zero value otherwise.

### GetCorrelatedQueryIndexOk

`func (o *SecurityMonitoringRuleQuery) GetCorrelatedQueryIndexOk() (*int32, bool)`

GetCorrelatedQueryIndexOk returns a tuple with the CorrelatedQueryIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedQueryIndex

`func (o *SecurityMonitoringRuleQuery) SetCorrelatedQueryIndex(v int32)`

SetCorrelatedQueryIndex sets CorrelatedQueryIndex field to given value.

### HasCorrelatedQueryIndex

`func (o *SecurityMonitoringRuleQuery) HasCorrelatedQueryIndex() bool`

HasCorrelatedQueryIndex returns a boolean if a field has been set.

### GetRuleId

`func (o *SecurityMonitoringRuleQuery) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *SecurityMonitoringRuleQuery) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *SecurityMonitoringRuleQuery) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


