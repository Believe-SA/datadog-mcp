# ObservabilityPipelineCustomProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. This field should always be set to &#x60;*&#x60; for the custom_processor processor. | [default to "*"]
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**Remaps** | [**[]ObservabilityPipelineCustomProcessorRemap**](ObservabilityPipelineCustomProcessorRemap.md) | Array of VRL remap rules. | 
**Type** | [**ObservabilityPipelineCustomProcessorType**](ObservabilityPipelineCustomProcessorType.md) |  | [default to CUSTOM_PROCESSOR]

## Methods

### NewObservabilityPipelineCustomProcessor

`func NewObservabilityPipelineCustomProcessor(id string, include string, inputs []string, remaps []ObservabilityPipelineCustomProcessorRemap, type_ ObservabilityPipelineCustomProcessorType, ) *ObservabilityPipelineCustomProcessor`

NewObservabilityPipelineCustomProcessor instantiates a new ObservabilityPipelineCustomProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineCustomProcessorWithDefaults

`func NewObservabilityPipelineCustomProcessorWithDefaults() *ObservabilityPipelineCustomProcessor`

NewObservabilityPipelineCustomProcessorWithDefaults instantiates a new ObservabilityPipelineCustomProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineCustomProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineCustomProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineCustomProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineCustomProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineCustomProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineCustomProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineCustomProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineCustomProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineCustomProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRemaps

`func (o *ObservabilityPipelineCustomProcessor) GetRemaps() []ObservabilityPipelineCustomProcessorRemap`

GetRemaps returns the Remaps field if non-nil, zero value otherwise.

### GetRemapsOk

`func (o *ObservabilityPipelineCustomProcessor) GetRemapsOk() (*[]ObservabilityPipelineCustomProcessorRemap, bool)`

GetRemapsOk returns a tuple with the Remaps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaps

`func (o *ObservabilityPipelineCustomProcessor) SetRemaps(v []ObservabilityPipelineCustomProcessorRemap)`

SetRemaps sets Remaps field to given value.


### GetType

`func (o *ObservabilityPipelineCustomProcessor) GetType() ObservabilityPipelineCustomProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineCustomProcessor) GetTypeOk() (*ObservabilityPipelineCustomProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineCustomProcessor) SetType(v ObservabilityPipelineCustomProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


