# ObservabilityPipelineConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Destinations** | [**[]ObservabilityPipelineConfigDestinationItem**](ObservabilityPipelineConfigDestinationItem.md) | A list of destination components where processed logs are sent. | 
**Processors** | Pointer to [**[]ObservabilityPipelineConfigProcessorItem**](ObservabilityPipelineConfigProcessorItem.md) | A list of processors that transform or enrich log data. | [optional] 
**Sources** | [**[]ObservabilityPipelineConfigSourceItem**](ObservabilityPipelineConfigSourceItem.md) | A list of configured data sources for the pipeline. | 

## Methods

### NewObservabilityPipelineConfig

`func NewObservabilityPipelineConfig(destinations []ObservabilityPipelineConfigDestinationItem, sources []ObservabilityPipelineConfigSourceItem, ) *ObservabilityPipelineConfig`

NewObservabilityPipelineConfig instantiates a new ObservabilityPipelineConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineConfigWithDefaults

`func NewObservabilityPipelineConfigWithDefaults() *ObservabilityPipelineConfig`

NewObservabilityPipelineConfigWithDefaults instantiates a new ObservabilityPipelineConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestinations

`func (o *ObservabilityPipelineConfig) GetDestinations() []ObservabilityPipelineConfigDestinationItem`

GetDestinations returns the Destinations field if non-nil, zero value otherwise.

### GetDestinationsOk

`func (o *ObservabilityPipelineConfig) GetDestinationsOk() (*[]ObservabilityPipelineConfigDestinationItem, bool)`

GetDestinationsOk returns a tuple with the Destinations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinations

`func (o *ObservabilityPipelineConfig) SetDestinations(v []ObservabilityPipelineConfigDestinationItem)`

SetDestinations sets Destinations field to given value.


### GetProcessors

`func (o *ObservabilityPipelineConfig) GetProcessors() []ObservabilityPipelineConfigProcessorItem`

GetProcessors returns the Processors field if non-nil, zero value otherwise.

### GetProcessorsOk

`func (o *ObservabilityPipelineConfig) GetProcessorsOk() (*[]ObservabilityPipelineConfigProcessorItem, bool)`

GetProcessorsOk returns a tuple with the Processors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessors

`func (o *ObservabilityPipelineConfig) SetProcessors(v []ObservabilityPipelineConfigProcessorItem)`

SetProcessors sets Processors field to given value.

### HasProcessors

`func (o *ObservabilityPipelineConfig) HasProcessors() bool`

HasProcessors returns a boolean if a field has been set.

### GetSources

`func (o *ObservabilityPipelineConfig) GetSources() []ObservabilityPipelineConfigSourceItem`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *ObservabilityPipelineConfig) GetSourcesOk() (*[]ObservabilityPipelineConfigSourceItem, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *ObservabilityPipelineConfig) SetSources(v []ObservabilityPipelineConfigSourceItem)`

SetSources sets Sources field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


