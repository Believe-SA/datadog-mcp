# ObservabilityPipelineOcsfMapperProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this processor. | 
**Mappings** | [**[]ObservabilityPipelineOcsfMapperProcessorMapping**](ObservabilityPipelineOcsfMapperProcessorMapping.md) | A list of mapping rules to convert events to the OCSF format. | 
**Type** | [**ObservabilityPipelineOcsfMapperProcessorType**](ObservabilityPipelineOcsfMapperProcessorType.md) |  | [default to OCSF_MAPPER]

## Methods

### NewObservabilityPipelineOcsfMapperProcessor

`func NewObservabilityPipelineOcsfMapperProcessor(id string, include string, inputs []string, mappings []ObservabilityPipelineOcsfMapperProcessorMapping, type_ ObservabilityPipelineOcsfMapperProcessorType, ) *ObservabilityPipelineOcsfMapperProcessor`

NewObservabilityPipelineOcsfMapperProcessor instantiates a new ObservabilityPipelineOcsfMapperProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineOcsfMapperProcessorWithDefaults

`func NewObservabilityPipelineOcsfMapperProcessorWithDefaults() *ObservabilityPipelineOcsfMapperProcessor`

NewObservabilityPipelineOcsfMapperProcessorWithDefaults instantiates a new ObservabilityPipelineOcsfMapperProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineOcsfMapperProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineOcsfMapperProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineOcsfMapperProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetMappings

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetMappings() []ObservabilityPipelineOcsfMapperProcessorMapping`

GetMappings returns the Mappings field if non-nil, zero value otherwise.

### GetMappingsOk

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetMappingsOk() (*[]ObservabilityPipelineOcsfMapperProcessorMapping, bool)`

GetMappingsOk returns a tuple with the Mappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappings

`func (o *ObservabilityPipelineOcsfMapperProcessor) SetMappings(v []ObservabilityPipelineOcsfMapperProcessorMapping)`

SetMappings sets Mappings field to given value.


### GetType

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetType() ObservabilityPipelineOcsfMapperProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineOcsfMapperProcessor) GetTypeOk() (*ObservabilityPipelineOcsfMapperProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineOcsfMapperProcessor) SetType(v ObservabilityPipelineOcsfMapperProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


