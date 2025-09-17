# ObservabilityPipelineCustomProcessorRemap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DropOnError** | **bool** | Whether to drop events that caused errors during processing. | 
**Enabled** | **bool** | Whether this remap rule is enabled. | 
**Include** | **string** | A Datadog search query used to filter events for this specific remap rule. | 
**Name** | **string** | A descriptive name for this remap rule. | 
**Source** | **string** | The VRL script source code that defines the processing logic. | 

## Methods

### NewObservabilityPipelineCustomProcessorRemap

`func NewObservabilityPipelineCustomProcessorRemap(dropOnError bool, enabled bool, include string, name string, source string, ) *ObservabilityPipelineCustomProcessorRemap`

NewObservabilityPipelineCustomProcessorRemap instantiates a new ObservabilityPipelineCustomProcessorRemap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineCustomProcessorRemapWithDefaults

`func NewObservabilityPipelineCustomProcessorRemapWithDefaults() *ObservabilityPipelineCustomProcessorRemap`

NewObservabilityPipelineCustomProcessorRemapWithDefaults instantiates a new ObservabilityPipelineCustomProcessorRemap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDropOnError

`func (o *ObservabilityPipelineCustomProcessorRemap) GetDropOnError() bool`

GetDropOnError returns the DropOnError field if non-nil, zero value otherwise.

### GetDropOnErrorOk

`func (o *ObservabilityPipelineCustomProcessorRemap) GetDropOnErrorOk() (*bool, bool)`

GetDropOnErrorOk returns a tuple with the DropOnError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDropOnError

`func (o *ObservabilityPipelineCustomProcessorRemap) SetDropOnError(v bool)`

SetDropOnError sets DropOnError field to given value.


### GetEnabled

`func (o *ObservabilityPipelineCustomProcessorRemap) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ObservabilityPipelineCustomProcessorRemap) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ObservabilityPipelineCustomProcessorRemap) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetInclude

`func (o *ObservabilityPipelineCustomProcessorRemap) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineCustomProcessorRemap) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineCustomProcessorRemap) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetName

`func (o *ObservabilityPipelineCustomProcessorRemap) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ObservabilityPipelineCustomProcessorRemap) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ObservabilityPipelineCustomProcessorRemap) SetName(v string)`

SetName sets Name field to given value.


### GetSource

`func (o *ObservabilityPipelineCustomProcessorRemap) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ObservabilityPipelineCustomProcessorRemap) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ObservabilityPipelineCustomProcessorRemap) SetSource(v string)`

SetSource sets Source field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


