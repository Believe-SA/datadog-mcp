# ObservabilityPipelineDatadogTagsProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | [**ObservabilityPipelineDatadogTagsProcessorAction**](ObservabilityPipelineDatadogTagsProcessorAction.md) |  | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Keys** | **[]string** | A list of tag keys. | 
**Mode** | [**ObservabilityPipelineDatadogTagsProcessorMode**](ObservabilityPipelineDatadogTagsProcessorMode.md) |  | 
**Type** | [**ObservabilityPipelineDatadogTagsProcessorType**](ObservabilityPipelineDatadogTagsProcessorType.md) |  | [default to DATADOG_TAGS]

## Methods

### NewObservabilityPipelineDatadogTagsProcessor

`func NewObservabilityPipelineDatadogTagsProcessor(action ObservabilityPipelineDatadogTagsProcessorAction, id string, include string, inputs []string, keys []string, mode ObservabilityPipelineDatadogTagsProcessorMode, type_ ObservabilityPipelineDatadogTagsProcessorType, ) *ObservabilityPipelineDatadogTagsProcessor`

NewObservabilityPipelineDatadogTagsProcessor instantiates a new ObservabilityPipelineDatadogTagsProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineDatadogTagsProcessorWithDefaults

`func NewObservabilityPipelineDatadogTagsProcessorWithDefaults() *ObservabilityPipelineDatadogTagsProcessor`

NewObservabilityPipelineDatadogTagsProcessorWithDefaults instantiates a new ObservabilityPipelineDatadogTagsProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetAction() ObservabilityPipelineDatadogTagsProcessorAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetActionOk() (*ObservabilityPipelineDatadogTagsProcessorAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetAction(v ObservabilityPipelineDatadogTagsProcessorAction)`

SetAction sets Action field to given value.


### GetId

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetKeys

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetKeys() []string`

GetKeys returns the Keys field if non-nil, zero value otherwise.

### GetKeysOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetKeysOk() (*[]string, bool)`

GetKeysOk returns a tuple with the Keys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeys

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetKeys(v []string)`

SetKeys sets Keys field to given value.


### GetMode

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetMode() ObservabilityPipelineDatadogTagsProcessorMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetModeOk() (*ObservabilityPipelineDatadogTagsProcessorMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetMode(v ObservabilityPipelineDatadogTagsProcessorMode)`

SetMode sets Mode field to given value.


### GetType

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetType() ObservabilityPipelineDatadogTagsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineDatadogTagsProcessor) GetTypeOk() (*ObservabilityPipelineDatadogTagsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineDatadogTagsProcessor) SetType(v ObservabilityPipelineDatadogTagsProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


