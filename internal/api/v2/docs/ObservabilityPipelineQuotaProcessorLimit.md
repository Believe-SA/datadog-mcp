# ObservabilityPipelineQuotaProcessorLimit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enforce** | [**ObservabilityPipelineQuotaProcessorLimitEnforceType**](ObservabilityPipelineQuotaProcessorLimitEnforceType.md) |  | 
**Limit** | **int64** | The limit for quota enforcement. | 

## Methods

### NewObservabilityPipelineQuotaProcessorLimit

`func NewObservabilityPipelineQuotaProcessorLimit(enforce ObservabilityPipelineQuotaProcessorLimitEnforceType, limit int64, ) *ObservabilityPipelineQuotaProcessorLimit`

NewObservabilityPipelineQuotaProcessorLimit instantiates a new ObservabilityPipelineQuotaProcessorLimit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineQuotaProcessorLimitWithDefaults

`func NewObservabilityPipelineQuotaProcessorLimitWithDefaults() *ObservabilityPipelineQuotaProcessorLimit`

NewObservabilityPipelineQuotaProcessorLimitWithDefaults instantiates a new ObservabilityPipelineQuotaProcessorLimit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnforce

`func (o *ObservabilityPipelineQuotaProcessorLimit) GetEnforce() ObservabilityPipelineQuotaProcessorLimitEnforceType`

GetEnforce returns the Enforce field if non-nil, zero value otherwise.

### GetEnforceOk

`func (o *ObservabilityPipelineQuotaProcessorLimit) GetEnforceOk() (*ObservabilityPipelineQuotaProcessorLimitEnforceType, bool)`

GetEnforceOk returns a tuple with the Enforce field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnforce

`func (o *ObservabilityPipelineQuotaProcessorLimit) SetEnforce(v ObservabilityPipelineQuotaProcessorLimitEnforceType)`

SetEnforce sets Enforce field to given value.


### GetLimit

`func (o *ObservabilityPipelineQuotaProcessorLimit) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ObservabilityPipelineQuotaProcessorLimit) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ObservabilityPipelineQuotaProcessorLimit) SetLimit(v int64)`

SetLimit sets Limit field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


