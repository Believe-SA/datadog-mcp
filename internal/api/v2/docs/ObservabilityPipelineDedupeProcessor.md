# ObservabilityPipelineDedupeProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | **[]string** | A list of log field paths to check for duplicates. | 
**Id** | **string** | The unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**Mode** | [**ObservabilityPipelineDedupeProcessorMode**](ObservabilityPipelineDedupeProcessorMode.md) |  | 
**Type** | [**ObservabilityPipelineDedupeProcessorType**](ObservabilityPipelineDedupeProcessorType.md) |  | [default to DEDUPE]

## Methods

### NewObservabilityPipelineDedupeProcessor

`func NewObservabilityPipelineDedupeProcessor(fields []string, id string, include string, inputs []string, mode ObservabilityPipelineDedupeProcessorMode, type_ ObservabilityPipelineDedupeProcessorType, ) *ObservabilityPipelineDedupeProcessor`

NewObservabilityPipelineDedupeProcessor instantiates a new ObservabilityPipelineDedupeProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineDedupeProcessorWithDefaults

`func NewObservabilityPipelineDedupeProcessorWithDefaults() *ObservabilityPipelineDedupeProcessor`

NewObservabilityPipelineDedupeProcessorWithDefaults instantiates a new ObservabilityPipelineDedupeProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ObservabilityPipelineDedupeProcessor) GetFields() []string`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineDedupeProcessor) GetFieldsOk() (*[]string, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineDedupeProcessor) SetFields(v []string)`

SetFields sets Fields field to given value.


### GetId

`func (o *ObservabilityPipelineDedupeProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineDedupeProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineDedupeProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineDedupeProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineDedupeProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineDedupeProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineDedupeProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineDedupeProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineDedupeProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetMode

`func (o *ObservabilityPipelineDedupeProcessor) GetMode() ObservabilityPipelineDedupeProcessorMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineDedupeProcessor) GetModeOk() (*ObservabilityPipelineDedupeProcessorMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineDedupeProcessor) SetMode(v ObservabilityPipelineDedupeProcessorMode)`

SetMode sets Mode field to given value.


### GetType

`func (o *ObservabilityPipelineDedupeProcessor) GetType() ObservabilityPipelineDedupeProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineDedupeProcessor) GetTypeOk() (*ObservabilityPipelineDedupeProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineDedupeProcessor) SetType(v ObservabilityPipelineDedupeProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


