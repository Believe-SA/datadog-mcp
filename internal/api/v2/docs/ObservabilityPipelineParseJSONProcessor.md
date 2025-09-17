# ObservabilityPipelineParseJSONProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | **string** | The name of the log field that contains a JSON string. | 
**Id** | **string** | A unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineParseJSONProcessorType**](ObservabilityPipelineParseJSONProcessorType.md) |  | [default to PARSE_JSON]

## Methods

### NewObservabilityPipelineParseJSONProcessor

`func NewObservabilityPipelineParseJSONProcessor(field string, id string, include string, inputs []string, type_ ObservabilityPipelineParseJSONProcessorType, ) *ObservabilityPipelineParseJSONProcessor`

NewObservabilityPipelineParseJSONProcessor instantiates a new ObservabilityPipelineParseJSONProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineParseJSONProcessorWithDefaults

`func NewObservabilityPipelineParseJSONProcessorWithDefaults() *ObservabilityPipelineParseJSONProcessor`

NewObservabilityPipelineParseJSONProcessorWithDefaults instantiates a new ObservabilityPipelineParseJSONProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *ObservabilityPipelineParseJSONProcessor) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ObservabilityPipelineParseJSONProcessor) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ObservabilityPipelineParseJSONProcessor) SetField(v string)`

SetField sets Field field to given value.


### GetId

`func (o *ObservabilityPipelineParseJSONProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineParseJSONProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineParseJSONProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineParseJSONProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineParseJSONProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineParseJSONProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineParseJSONProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineParseJSONProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineParseJSONProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineParseJSONProcessor) GetType() ObservabilityPipelineParseJSONProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineParseJSONProcessor) GetTypeOk() (*ObservabilityPipelineParseJSONProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineParseJSONProcessor) SetType(v ObservabilityPipelineParseJSONProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


