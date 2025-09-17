# ObservabilityPipelineRemoveFieldsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | **[]string** | A list of field names to be removed from each log event. | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | The &#x60;PipelineRemoveFieldsProcessor&#x60; &#x60;inputs&#x60;. | 
**Type** | [**ObservabilityPipelineRemoveFieldsProcessorType**](ObservabilityPipelineRemoveFieldsProcessorType.md) |  | [default to REMOVE_FIELDS]

## Methods

### NewObservabilityPipelineRemoveFieldsProcessor

`func NewObservabilityPipelineRemoveFieldsProcessor(fields []string, id string, include string, inputs []string, type_ ObservabilityPipelineRemoveFieldsProcessorType, ) *ObservabilityPipelineRemoveFieldsProcessor`

NewObservabilityPipelineRemoveFieldsProcessor instantiates a new ObservabilityPipelineRemoveFieldsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineRemoveFieldsProcessorWithDefaults

`func NewObservabilityPipelineRemoveFieldsProcessorWithDefaults() *ObservabilityPipelineRemoveFieldsProcessor`

NewObservabilityPipelineRemoveFieldsProcessorWithDefaults instantiates a new ObservabilityPipelineRemoveFieldsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetFields() []string`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetFieldsOk() (*[]string, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineRemoveFieldsProcessor) SetFields(v []string)`

SetFields sets Fields field to given value.


### GetId

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineRemoveFieldsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineRemoveFieldsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineRemoveFieldsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetType() ObservabilityPipelineRemoveFieldsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineRemoveFieldsProcessor) GetTypeOk() (*ObservabilityPipelineRemoveFieldsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineRemoveFieldsProcessor) SetType(v ObservabilityPipelineRemoveFieldsProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


