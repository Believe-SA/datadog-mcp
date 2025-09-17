# ObservabilityPipelineAddFieldsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | [**[]ObservabilityPipelineFieldValue**](ObservabilityPipelineFieldValue.md) | A list of static fields (key-value pairs) that is added to each log event processed by this component. | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineAddFieldsProcessorType**](ObservabilityPipelineAddFieldsProcessorType.md) |  | [default to ADD_FIELDS]

## Methods

### NewObservabilityPipelineAddFieldsProcessor

`func NewObservabilityPipelineAddFieldsProcessor(fields []ObservabilityPipelineFieldValue, id string, include string, inputs []string, type_ ObservabilityPipelineAddFieldsProcessorType, ) *ObservabilityPipelineAddFieldsProcessor`

NewObservabilityPipelineAddFieldsProcessor instantiates a new ObservabilityPipelineAddFieldsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAddFieldsProcessorWithDefaults

`func NewObservabilityPipelineAddFieldsProcessorWithDefaults() *ObservabilityPipelineAddFieldsProcessor`

NewObservabilityPipelineAddFieldsProcessorWithDefaults instantiates a new ObservabilityPipelineAddFieldsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ObservabilityPipelineAddFieldsProcessor) GetFields() []ObservabilityPipelineFieldValue`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineAddFieldsProcessor) GetFieldsOk() (*[]ObservabilityPipelineFieldValue, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineAddFieldsProcessor) SetFields(v []ObservabilityPipelineFieldValue)`

SetFields sets Fields field to given value.


### GetId

`func (o *ObservabilityPipelineAddFieldsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAddFieldsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAddFieldsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineAddFieldsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineAddFieldsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineAddFieldsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineAddFieldsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineAddFieldsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineAddFieldsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineAddFieldsProcessor) GetType() ObservabilityPipelineAddFieldsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAddFieldsProcessor) GetTypeOk() (*ObservabilityPipelineAddFieldsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAddFieldsProcessor) SetType(v ObservabilityPipelineAddFieldsProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


