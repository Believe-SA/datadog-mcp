# WorkflowTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 
**WorkflowTrigger** | **map[string]interface{}** | Trigger a workflow from the Datadog UI. Only required if no other trigger exists. | 

## Methods

### NewWorkflowTriggerWrapper

`func NewWorkflowTriggerWrapper(workflowTrigger map[string]interface{}, ) *WorkflowTriggerWrapper`

NewWorkflowTriggerWrapper instantiates a new WorkflowTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowTriggerWrapperWithDefaults

`func NewWorkflowTriggerWrapperWithDefaults() *WorkflowTriggerWrapper`

NewWorkflowTriggerWrapperWithDefaults instantiates a new WorkflowTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartStepNames

`func (o *WorkflowTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *WorkflowTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *WorkflowTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *WorkflowTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.

### GetWorkflowTrigger

`func (o *WorkflowTriggerWrapper) GetWorkflowTrigger() map[string]interface{}`

GetWorkflowTrigger returns the WorkflowTrigger field if non-nil, zero value otherwise.

### GetWorkflowTriggerOk

`func (o *WorkflowTriggerWrapper) GetWorkflowTriggerOk() (*map[string]interface{}, bool)`

GetWorkflowTriggerOk returns a tuple with the WorkflowTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowTrigger

`func (o *WorkflowTriggerWrapper) SetWorkflowTrigger(v map[string]interface{})`

SetWorkflowTrigger sets WorkflowTrigger field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


