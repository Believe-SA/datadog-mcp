# ObservabilityPipelineRenameFieldsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | [**[]ObservabilityPipelineRenameFieldsProcessorField**](ObservabilityPipelineRenameFieldsProcessorField.md) | A list of rename rules specifying which fields to rename in the event, what to rename them to, and whether to preserve the original fields. | 
**Id** | **string** | A unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineRenameFieldsProcessorType**](ObservabilityPipelineRenameFieldsProcessorType.md) |  | [default to RENAME_FIELDS]

## Methods

### NewObservabilityPipelineRenameFieldsProcessor

`func NewObservabilityPipelineRenameFieldsProcessor(fields []ObservabilityPipelineRenameFieldsProcessorField, id string, include string, inputs []string, type_ ObservabilityPipelineRenameFieldsProcessorType, ) *ObservabilityPipelineRenameFieldsProcessor`

NewObservabilityPipelineRenameFieldsProcessor instantiates a new ObservabilityPipelineRenameFieldsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineRenameFieldsProcessorWithDefaults

`func NewObservabilityPipelineRenameFieldsProcessorWithDefaults() *ObservabilityPipelineRenameFieldsProcessor`

NewObservabilityPipelineRenameFieldsProcessorWithDefaults instantiates a new ObservabilityPipelineRenameFieldsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetFields() []ObservabilityPipelineRenameFieldsProcessorField`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetFieldsOk() (*[]ObservabilityPipelineRenameFieldsProcessorField, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineRenameFieldsProcessor) SetFields(v []ObservabilityPipelineRenameFieldsProcessorField)`

SetFields sets Fields field to given value.


### GetId

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineRenameFieldsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineRenameFieldsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineRenameFieldsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetType() ObservabilityPipelineRenameFieldsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineRenameFieldsProcessor) GetTypeOk() (*ObservabilityPipelineRenameFieldsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineRenameFieldsProcessor) SetType(v ObservabilityPipelineRenameFieldsProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


