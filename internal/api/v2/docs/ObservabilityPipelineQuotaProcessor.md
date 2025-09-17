# ObservabilityPipelineQuotaProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DropEvents** | **bool** | If set to &#x60;true&#x60;, logs that matched the quota filter and sent after the quota has been met are dropped; only logs that did not match the filter query continue through the pipeline. | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**IgnoreWhenMissingPartitions** | Pointer to **bool** | If &#x60;true&#x60;, the processor skips quota checks when partition fields are missing from the logs. | [optional] 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Limit** | [**ObservabilityPipelineQuotaProcessorLimit**](ObservabilityPipelineQuotaProcessorLimit.md) |  | 
**Name** | **string** | Name of the quota. | 
**OverflowAction** | Pointer to [**ObservabilityPipelineQuotaProcessorOverflowAction**](ObservabilityPipelineQuotaProcessorOverflowAction.md) |  | [optional] 
**Overrides** | Pointer to [**[]ObservabilityPipelineQuotaProcessorOverride**](ObservabilityPipelineQuotaProcessorOverride.md) | A list of alternate quota rules that apply to specific sets of events, identified by matching field values. Each override can define a custom limit. | [optional] 
**PartitionFields** | Pointer to **[]string** | A list of fields used to segment log traffic for quota enforcement. Quotas are tracked independently by unique combinations of these field values. | [optional] 
**Type** | [**ObservabilityPipelineQuotaProcessorType**](ObservabilityPipelineQuotaProcessorType.md) |  | [default to QUOTA]

## Methods

### NewObservabilityPipelineQuotaProcessor

`func NewObservabilityPipelineQuotaProcessor(dropEvents bool, id string, include string, inputs []string, limit ObservabilityPipelineQuotaProcessorLimit, name string, type_ ObservabilityPipelineQuotaProcessorType, ) *ObservabilityPipelineQuotaProcessor`

NewObservabilityPipelineQuotaProcessor instantiates a new ObservabilityPipelineQuotaProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineQuotaProcessorWithDefaults

`func NewObservabilityPipelineQuotaProcessorWithDefaults() *ObservabilityPipelineQuotaProcessor`

NewObservabilityPipelineQuotaProcessorWithDefaults instantiates a new ObservabilityPipelineQuotaProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDropEvents

`func (o *ObservabilityPipelineQuotaProcessor) GetDropEvents() bool`

GetDropEvents returns the DropEvents field if non-nil, zero value otherwise.

### GetDropEventsOk

`func (o *ObservabilityPipelineQuotaProcessor) GetDropEventsOk() (*bool, bool)`

GetDropEventsOk returns a tuple with the DropEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDropEvents

`func (o *ObservabilityPipelineQuotaProcessor) SetDropEvents(v bool)`

SetDropEvents sets DropEvents field to given value.


### GetId

`func (o *ObservabilityPipelineQuotaProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineQuotaProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineQuotaProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineQuotaProcessor) GetIgnoreWhenMissingPartitions() bool`

GetIgnoreWhenMissingPartitions returns the IgnoreWhenMissingPartitions field if non-nil, zero value otherwise.

### GetIgnoreWhenMissingPartitionsOk

`func (o *ObservabilityPipelineQuotaProcessor) GetIgnoreWhenMissingPartitionsOk() (*bool, bool)`

GetIgnoreWhenMissingPartitionsOk returns a tuple with the IgnoreWhenMissingPartitions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineQuotaProcessor) SetIgnoreWhenMissingPartitions(v bool)`

SetIgnoreWhenMissingPartitions sets IgnoreWhenMissingPartitions field to given value.

### HasIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineQuotaProcessor) HasIgnoreWhenMissingPartitions() bool`

HasIgnoreWhenMissingPartitions returns a boolean if a field has been set.

### GetInclude

`func (o *ObservabilityPipelineQuotaProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineQuotaProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineQuotaProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineQuotaProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineQuotaProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineQuotaProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetLimit

`func (o *ObservabilityPipelineQuotaProcessor) GetLimit() ObservabilityPipelineQuotaProcessorLimit`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ObservabilityPipelineQuotaProcessor) GetLimitOk() (*ObservabilityPipelineQuotaProcessorLimit, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ObservabilityPipelineQuotaProcessor) SetLimit(v ObservabilityPipelineQuotaProcessorLimit)`

SetLimit sets Limit field to given value.


### GetName

`func (o *ObservabilityPipelineQuotaProcessor) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ObservabilityPipelineQuotaProcessor) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ObservabilityPipelineQuotaProcessor) SetName(v string)`

SetName sets Name field to given value.


### GetOverflowAction

`func (o *ObservabilityPipelineQuotaProcessor) GetOverflowAction() ObservabilityPipelineQuotaProcessorOverflowAction`

GetOverflowAction returns the OverflowAction field if non-nil, zero value otherwise.

### GetOverflowActionOk

`func (o *ObservabilityPipelineQuotaProcessor) GetOverflowActionOk() (*ObservabilityPipelineQuotaProcessorOverflowAction, bool)`

GetOverflowActionOk returns a tuple with the OverflowAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverflowAction

`func (o *ObservabilityPipelineQuotaProcessor) SetOverflowAction(v ObservabilityPipelineQuotaProcessorOverflowAction)`

SetOverflowAction sets OverflowAction field to given value.

### HasOverflowAction

`func (o *ObservabilityPipelineQuotaProcessor) HasOverflowAction() bool`

HasOverflowAction returns a boolean if a field has been set.

### GetOverrides

`func (o *ObservabilityPipelineQuotaProcessor) GetOverrides() []ObservabilityPipelineQuotaProcessorOverride`

GetOverrides returns the Overrides field if non-nil, zero value otherwise.

### GetOverridesOk

`func (o *ObservabilityPipelineQuotaProcessor) GetOverridesOk() (*[]ObservabilityPipelineQuotaProcessorOverride, bool)`

GetOverridesOk returns a tuple with the Overrides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrides

`func (o *ObservabilityPipelineQuotaProcessor) SetOverrides(v []ObservabilityPipelineQuotaProcessorOverride)`

SetOverrides sets Overrides field to given value.

### HasOverrides

`func (o *ObservabilityPipelineQuotaProcessor) HasOverrides() bool`

HasOverrides returns a boolean if a field has been set.

### GetPartitionFields

`func (o *ObservabilityPipelineQuotaProcessor) GetPartitionFields() []string`

GetPartitionFields returns the PartitionFields field if non-nil, zero value otherwise.

### GetPartitionFieldsOk

`func (o *ObservabilityPipelineQuotaProcessor) GetPartitionFieldsOk() (*[]string, bool)`

GetPartitionFieldsOk returns a tuple with the PartitionFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartitionFields

`func (o *ObservabilityPipelineQuotaProcessor) SetPartitionFields(v []string)`

SetPartitionFields sets PartitionFields field to given value.

### HasPartitionFields

`func (o *ObservabilityPipelineQuotaProcessor) HasPartitionFields() bool`

HasPartitionFields returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineQuotaProcessor) GetType() ObservabilityPipelineQuotaProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineQuotaProcessor) GetTypeOk() (*ObservabilityPipelineQuotaProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineQuotaProcessor) SetType(v ObservabilityPipelineQuotaProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


