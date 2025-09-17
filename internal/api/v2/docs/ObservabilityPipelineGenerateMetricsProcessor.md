# ObservabilityPipelineGenerateMetricsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this processor. | 
**Metrics** | [**[]ObservabilityPipelineGeneratedMetric**](ObservabilityPipelineGeneratedMetric.md) | Configuration for generating individual metrics. | 
**Type** | [**ObservabilityPipelineGenerateMetricsProcessorType**](ObservabilityPipelineGenerateMetricsProcessorType.md) |  | [default to GENERATE_DATADOG_METRICS]

## Methods

### NewObservabilityPipelineGenerateMetricsProcessor

`func NewObservabilityPipelineGenerateMetricsProcessor(id string, include string, inputs []string, metrics []ObservabilityPipelineGeneratedMetric, type_ ObservabilityPipelineGenerateMetricsProcessorType, ) *ObservabilityPipelineGenerateMetricsProcessor`

NewObservabilityPipelineGenerateMetricsProcessor instantiates a new ObservabilityPipelineGenerateMetricsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineGenerateMetricsProcessorWithDefaults

`func NewObservabilityPipelineGenerateMetricsProcessorWithDefaults() *ObservabilityPipelineGenerateMetricsProcessor`

NewObservabilityPipelineGenerateMetricsProcessorWithDefaults instantiates a new ObservabilityPipelineGenerateMetricsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineGenerateMetricsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineGenerateMetricsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineGenerateMetricsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetMetrics

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetMetrics() []ObservabilityPipelineGeneratedMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetMetricsOk() (*[]ObservabilityPipelineGeneratedMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *ObservabilityPipelineGenerateMetricsProcessor) SetMetrics(v []ObservabilityPipelineGeneratedMetric)`

SetMetrics sets Metrics field to given value.


### GetType

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetType() ObservabilityPipelineGenerateMetricsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineGenerateMetricsProcessor) GetTypeOk() (*ObservabilityPipelineGenerateMetricsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineGenerateMetricsProcessor) SetType(v ObservabilityPipelineGenerateMetricsProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


