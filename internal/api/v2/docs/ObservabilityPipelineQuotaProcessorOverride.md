# ObservabilityPipelineQuotaProcessorOverride

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | [**[]ObservabilityPipelineFieldValue**](ObservabilityPipelineFieldValue.md) | A list of field matchers used to apply a specific override. If an event matches all listed key-value pairs, the corresponding override limit is enforced. | 
**Limit** | [**ObservabilityPipelineQuotaProcessorLimit**](ObservabilityPipelineQuotaProcessorLimit.md) |  | 

## Methods

### NewObservabilityPipelineQuotaProcessorOverride

`func NewObservabilityPipelineQuotaProcessorOverride(fields []ObservabilityPipelineFieldValue, limit ObservabilityPipelineQuotaProcessorLimit, ) *ObservabilityPipelineQuotaProcessorOverride`

NewObservabilityPipelineQuotaProcessorOverride instantiates a new ObservabilityPipelineQuotaProcessorOverride object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineQuotaProcessorOverrideWithDefaults

`func NewObservabilityPipelineQuotaProcessorOverrideWithDefaults() *ObservabilityPipelineQuotaProcessorOverride`

NewObservabilityPipelineQuotaProcessorOverrideWithDefaults instantiates a new ObservabilityPipelineQuotaProcessorOverride object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ObservabilityPipelineQuotaProcessorOverride) GetFields() []ObservabilityPipelineFieldValue`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineQuotaProcessorOverride) GetFieldsOk() (*[]ObservabilityPipelineFieldValue, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineQuotaProcessorOverride) SetFields(v []ObservabilityPipelineFieldValue)`

SetFields sets Fields field to given value.


### GetLimit

`func (o *ObservabilityPipelineQuotaProcessorOverride) GetLimit() ObservabilityPipelineQuotaProcessorLimit`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ObservabilityPipelineQuotaProcessorOverride) GetLimitOk() (*ObservabilityPipelineQuotaProcessorLimit, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ObservabilityPipelineQuotaProcessorOverride) SetLimit(v ObservabilityPipelineQuotaProcessorLimit)`

SetLimit sets Limit field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


