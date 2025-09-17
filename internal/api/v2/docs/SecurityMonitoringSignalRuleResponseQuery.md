# SecurityMonitoringSignalRuleResponseQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**SecurityMonitoringRuleQueryAggregation**](SecurityMonitoringRuleQueryAggregation.md) |  | [optional] 
**CorrelatedByFields** | Pointer to **[]string** | Fields to correlate by. | [optional] 
**CorrelatedQueryIndex** | Pointer to **int32** | Index of the rule query used to retrieve the correlated field. | [optional] 
**DefaultRuleId** | Pointer to **string** | Default Rule ID to match on signals. | [optional] 
**DistinctFields** | Pointer to **[]string** | Field for which the cardinality is measured. Sent as an array. | [optional] 
**GroupByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**Metrics** | Pointer to **[]string** | Group of target fields to aggregate over. | [optional] 
**Name** | Pointer to **string** | Name of the query. | [optional] 
**RuleId** | Pointer to **string** | Rule ID to match on signals. | [optional] 

## Methods

### NewSecurityMonitoringSignalRuleResponseQuery

`func NewSecurityMonitoringSignalRuleResponseQuery() *SecurityMonitoringSignalRuleResponseQuery`

NewSecurityMonitoringSignalRuleResponseQuery instantiates a new SecurityMonitoringSignalRuleResponseQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalRuleResponseQueryWithDefaults

`func NewSecurityMonitoringSignalRuleResponseQueryWithDefaults() *SecurityMonitoringSignalRuleResponseQuery`

NewSecurityMonitoringSignalRuleResponseQueryWithDefaults instantiates a new SecurityMonitoringSignalRuleResponseQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetAggregation() SecurityMonitoringRuleQueryAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetAggregationOk() (*SecurityMonitoringRuleQueryAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetAggregation(v SecurityMonitoringRuleQueryAggregation)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetCorrelatedByFields() []string`

GetCorrelatedByFields returns the CorrelatedByFields field if non-nil, zero value otherwise.

### GetCorrelatedByFieldsOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetCorrelatedByFieldsOk() (*[]string, bool)`

GetCorrelatedByFieldsOk returns a tuple with the CorrelatedByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetCorrelatedByFields(v []string)`

SetCorrelatedByFields sets CorrelatedByFields field to given value.

### HasCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasCorrelatedByFields() bool`

HasCorrelatedByFields returns a boolean if a field has been set.

### GetCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetCorrelatedQueryIndex() int32`

GetCorrelatedQueryIndex returns the CorrelatedQueryIndex field if non-nil, zero value otherwise.

### GetCorrelatedQueryIndexOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetCorrelatedQueryIndexOk() (*int32, bool)`

GetCorrelatedQueryIndexOk returns a tuple with the CorrelatedQueryIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetCorrelatedQueryIndex(v int32)`

SetCorrelatedQueryIndex sets CorrelatedQueryIndex field to given value.

### HasCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasCorrelatedQueryIndex() bool`

HasCorrelatedQueryIndex returns a boolean if a field has been set.

### GetDefaultRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetDefaultRuleId() string`

GetDefaultRuleId returns the DefaultRuleId field if non-nil, zero value otherwise.

### GetDefaultRuleIdOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetDefaultRuleIdOk() (*string, bool)`

GetDefaultRuleIdOk returns a tuple with the DefaultRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetDefaultRuleId(v string)`

SetDefaultRuleId sets DefaultRuleId field to given value.

### HasDefaultRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasDefaultRuleId() bool`

HasDefaultRuleId returns a boolean if a field has been set.

### GetDistinctFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetDistinctFields() []string`

GetDistinctFields returns the DistinctFields field if non-nil, zero value otherwise.

### GetDistinctFieldsOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetDistinctFieldsOk() (*[]string, bool)`

GetDistinctFieldsOk returns a tuple with the DistinctFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistinctFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetDistinctFields(v []string)`

SetDistinctFields sets DistinctFields field to given value.

### HasDistinctFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasDistinctFields() bool`

HasDistinctFields returns a boolean if a field has been set.

### GetGroupByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetGroupByFields() []string`

GetGroupByFields returns the GroupByFields field if non-nil, zero value otherwise.

### GetGroupByFieldsOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetGroupByFieldsOk() (*[]string, bool)`

GetGroupByFieldsOk returns a tuple with the GroupByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetGroupByFields(v []string)`

SetGroupByFields sets GroupByFields field to given value.

### HasGroupByFields

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasGroupByFields() bool`

HasGroupByFields returns a boolean if a field has been set.

### GetMetrics

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *SecurityMonitoringSignalRuleResponseQuery) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *SecurityMonitoringSignalRuleResponseQuery) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


