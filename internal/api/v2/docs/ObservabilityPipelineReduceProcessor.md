# ObservabilityPipelineReduceProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupBy** | **[]string** | A list of fields used to group log events for merging. | 
**Id** | **string** | The unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**MergeStrategies** | [**[]ObservabilityPipelineReduceProcessorMergeStrategy**](ObservabilityPipelineReduceProcessorMergeStrategy.md) | List of merge strategies defining how values from grouped events should be combined. | 
**Type** | [**ObservabilityPipelineReduceProcessorType**](ObservabilityPipelineReduceProcessorType.md) |  | [default to REDUCE]

## Methods

### NewObservabilityPipelineReduceProcessor

`func NewObservabilityPipelineReduceProcessor(groupBy []string, id string, include string, inputs []string, mergeStrategies []ObservabilityPipelineReduceProcessorMergeStrategy, type_ ObservabilityPipelineReduceProcessorType, ) *ObservabilityPipelineReduceProcessor`

NewObservabilityPipelineReduceProcessor instantiates a new ObservabilityPipelineReduceProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineReduceProcessorWithDefaults

`func NewObservabilityPipelineReduceProcessorWithDefaults() *ObservabilityPipelineReduceProcessor`

NewObservabilityPipelineReduceProcessorWithDefaults instantiates a new ObservabilityPipelineReduceProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupBy

`func (o *ObservabilityPipelineReduceProcessor) GetGroupBy() []string`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ObservabilityPipelineReduceProcessor) GetGroupByOk() (*[]string, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ObservabilityPipelineReduceProcessor) SetGroupBy(v []string)`

SetGroupBy sets GroupBy field to given value.


### GetId

`func (o *ObservabilityPipelineReduceProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineReduceProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineReduceProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineReduceProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineReduceProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineReduceProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineReduceProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineReduceProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineReduceProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetMergeStrategies

`func (o *ObservabilityPipelineReduceProcessor) GetMergeStrategies() []ObservabilityPipelineReduceProcessorMergeStrategy`

GetMergeStrategies returns the MergeStrategies field if non-nil, zero value otherwise.

### GetMergeStrategiesOk

`func (o *ObservabilityPipelineReduceProcessor) GetMergeStrategiesOk() (*[]ObservabilityPipelineReduceProcessorMergeStrategy, bool)`

GetMergeStrategiesOk returns a tuple with the MergeStrategies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMergeStrategies

`func (o *ObservabilityPipelineReduceProcessor) SetMergeStrategies(v []ObservabilityPipelineReduceProcessorMergeStrategy)`

SetMergeStrategies sets MergeStrategies field to given value.


### GetType

`func (o *ObservabilityPipelineReduceProcessor) GetType() ObservabilityPipelineReduceProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineReduceProcessor) GetTypeOk() (*ObservabilityPipelineReduceProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineReduceProcessor) SetType(v ObservabilityPipelineReduceProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


