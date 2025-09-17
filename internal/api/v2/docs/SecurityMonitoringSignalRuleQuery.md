# SecurityMonitoringSignalRuleQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregation** | Pointer to [**SecurityMonitoringRuleQueryAggregation**](SecurityMonitoringRuleQueryAggregation.md) |  | [optional] 
**CorrelatedByFields** | Pointer to **[]string** | Fields to group by. | [optional] 
**CorrelatedQueryIndex** | Pointer to **int32** | Index of the rule query used to retrieve the correlated field. | [optional] 
**Metrics** | Pointer to **[]string** | Group of target fields to aggregate over. | [optional] 
**Name** | Pointer to **string** | Name of the query. | [optional] 
**RuleId** | **string** | Rule ID to match on signals. | 

## Methods

### NewSecurityMonitoringSignalRuleQuery

`func NewSecurityMonitoringSignalRuleQuery(ruleId string, ) *SecurityMonitoringSignalRuleQuery`

NewSecurityMonitoringSignalRuleQuery instantiates a new SecurityMonitoringSignalRuleQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalRuleQueryWithDefaults

`func NewSecurityMonitoringSignalRuleQueryWithDefaults() *SecurityMonitoringSignalRuleQuery`

NewSecurityMonitoringSignalRuleQueryWithDefaults instantiates a new SecurityMonitoringSignalRuleQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregation

`func (o *SecurityMonitoringSignalRuleQuery) GetAggregation() SecurityMonitoringRuleQueryAggregation`

GetAggregation returns the Aggregation field if non-nil, zero value otherwise.

### GetAggregationOk

`func (o *SecurityMonitoringSignalRuleQuery) GetAggregationOk() (*SecurityMonitoringRuleQueryAggregation, bool)`

GetAggregationOk returns a tuple with the Aggregation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregation

`func (o *SecurityMonitoringSignalRuleQuery) SetAggregation(v SecurityMonitoringRuleQueryAggregation)`

SetAggregation sets Aggregation field to given value.

### HasAggregation

`func (o *SecurityMonitoringSignalRuleQuery) HasAggregation() bool`

HasAggregation returns a boolean if a field has been set.

### GetCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleQuery) GetCorrelatedByFields() []string`

GetCorrelatedByFields returns the CorrelatedByFields field if non-nil, zero value otherwise.

### GetCorrelatedByFieldsOk

`func (o *SecurityMonitoringSignalRuleQuery) GetCorrelatedByFieldsOk() (*[]string, bool)`

GetCorrelatedByFieldsOk returns a tuple with the CorrelatedByFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleQuery) SetCorrelatedByFields(v []string)`

SetCorrelatedByFields sets CorrelatedByFields field to given value.

### HasCorrelatedByFields

`func (o *SecurityMonitoringSignalRuleQuery) HasCorrelatedByFields() bool`

HasCorrelatedByFields returns a boolean if a field has been set.

### GetCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleQuery) GetCorrelatedQueryIndex() int32`

GetCorrelatedQueryIndex returns the CorrelatedQueryIndex field if non-nil, zero value otherwise.

### GetCorrelatedQueryIndexOk

`func (o *SecurityMonitoringSignalRuleQuery) GetCorrelatedQueryIndexOk() (*int32, bool)`

GetCorrelatedQueryIndexOk returns a tuple with the CorrelatedQueryIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleQuery) SetCorrelatedQueryIndex(v int32)`

SetCorrelatedQueryIndex sets CorrelatedQueryIndex field to given value.

### HasCorrelatedQueryIndex

`func (o *SecurityMonitoringSignalRuleQuery) HasCorrelatedQueryIndex() bool`

HasCorrelatedQueryIndex returns a boolean if a field has been set.

### GetMetrics

`func (o *SecurityMonitoringSignalRuleQuery) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SecurityMonitoringSignalRuleQuery) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SecurityMonitoringSignalRuleQuery) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *SecurityMonitoringSignalRuleQuery) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringSignalRuleQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringSignalRuleQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringSignalRuleQuery) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringSignalRuleQuery) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRuleId

`func (o *SecurityMonitoringSignalRuleQuery) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *SecurityMonitoringSignalRuleQuery) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *SecurityMonitoringSignalRuleQuery) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


