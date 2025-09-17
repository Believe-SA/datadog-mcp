# ObservabilityPipelineAddEnvVarsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this processor in the pipeline. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**Type** | [**ObservabilityPipelineAddEnvVarsProcessorType**](ObservabilityPipelineAddEnvVarsProcessorType.md) |  | [default to ADD_ENV_VARS]
**Variables** | [**[]ObservabilityPipelineAddEnvVarsProcessorVariable**](ObservabilityPipelineAddEnvVarsProcessorVariable.md) | A list of environment variable mappings to apply to log fields. | 

## Methods

### NewObservabilityPipelineAddEnvVarsProcessor

`func NewObservabilityPipelineAddEnvVarsProcessor(id string, include string, inputs []string, type_ ObservabilityPipelineAddEnvVarsProcessorType, variables []ObservabilityPipelineAddEnvVarsProcessorVariable, ) *ObservabilityPipelineAddEnvVarsProcessor`

NewObservabilityPipelineAddEnvVarsProcessor instantiates a new ObservabilityPipelineAddEnvVarsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAddEnvVarsProcessorWithDefaults

`func NewObservabilityPipelineAddEnvVarsProcessorWithDefaults() *ObservabilityPipelineAddEnvVarsProcessor`

NewObservabilityPipelineAddEnvVarsProcessorWithDefaults instantiates a new ObservabilityPipelineAddEnvVarsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAddEnvVarsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineAddEnvVarsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineAddEnvVarsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetType() ObservabilityPipelineAddEnvVarsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetTypeOk() (*ObservabilityPipelineAddEnvVarsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAddEnvVarsProcessor) SetType(v ObservabilityPipelineAddEnvVarsProcessorType)`

SetType sets Type field to given value.


### GetVariables

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetVariables() []ObservabilityPipelineAddEnvVarsProcessorVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *ObservabilityPipelineAddEnvVarsProcessor) GetVariablesOk() (*[]ObservabilityPipelineAddEnvVarsProcessorVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *ObservabilityPipelineAddEnvVarsProcessor) SetVariables(v []ObservabilityPipelineAddEnvVarsProcessorVariable)`

SetVariables sets Variables field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


