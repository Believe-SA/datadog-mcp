# NotebookTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NotebookTrigger** | **map[string]interface{}** | Trigger a workflow from a Notebook. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewNotebookTriggerWrapper

`func NewNotebookTriggerWrapper(notebookTrigger map[string]interface{}, ) *NotebookTriggerWrapper`

NewNotebookTriggerWrapper instantiates a new NotebookTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotebookTriggerWrapperWithDefaults

`func NewNotebookTriggerWrapperWithDefaults() *NotebookTriggerWrapper`

NewNotebookTriggerWrapperWithDefaults instantiates a new NotebookTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNotebookTrigger

`func (o *NotebookTriggerWrapper) GetNotebookTrigger() map[string]interface{}`

GetNotebookTrigger returns the NotebookTrigger field if non-nil, zero value otherwise.

### GetNotebookTriggerOk

`func (o *NotebookTriggerWrapper) GetNotebookTriggerOk() (*map[string]interface{}, bool)`

GetNotebookTriggerOk returns a tuple with the NotebookTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotebookTrigger

`func (o *NotebookTriggerWrapper) SetNotebookTrigger(v map[string]interface{})`

SetNotebookTrigger sets NotebookTrigger field to given value.


### GetStartStepNames

`func (o *NotebookTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *NotebookTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *NotebookTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *NotebookTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


