# ObservabilityPipelineOcsfMapperProcessorMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Include** | **string** | A Datadog search query used to select the logs that this mapping should apply to. | 
**Mapping** | [**ObservabilityPipelineOcsfMappingLibrary**](ObservabilityPipelineOcsfMappingLibrary.md) |  | 

## Methods

### NewObservabilityPipelineOcsfMapperProcessorMapping

`func NewObservabilityPipelineOcsfMapperProcessorMapping(include string, mapping ObservabilityPipelineOcsfMappingLibrary, ) *ObservabilityPipelineOcsfMapperProcessorMapping`

NewObservabilityPipelineOcsfMapperProcessorMapping instantiates a new ObservabilityPipelineOcsfMapperProcessorMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineOcsfMapperProcessorMappingWithDefaults

`func NewObservabilityPipelineOcsfMapperProcessorMappingWithDefaults() *ObservabilityPipelineOcsfMapperProcessorMapping`

NewObservabilityPipelineOcsfMapperProcessorMappingWithDefaults instantiates a new ObservabilityPipelineOcsfMapperProcessorMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInclude

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetMapping

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) GetMapping() ObservabilityPipelineOcsfMappingLibrary`

GetMapping returns the Mapping field if non-nil, zero value otherwise.

### GetMappingOk

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) GetMappingOk() (*ObservabilityPipelineOcsfMappingLibrary, bool)`

GetMappingOk returns a tuple with the Mapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMapping

`func (o *ObservabilityPipelineOcsfMapperProcessorMapping) SetMapping(v ObservabilityPipelineOcsfMappingLibrary)`

SetMapping sets Mapping field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


