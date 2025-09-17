# ChangeEventTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChangeEventTrigger** | **map[string]interface{}** | Trigger a workflow from a Change Event. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewChangeEventTriggerWrapper

`func NewChangeEventTriggerWrapper(changeEventTrigger map[string]interface{}, ) *ChangeEventTriggerWrapper`

NewChangeEventTriggerWrapper instantiates a new ChangeEventTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventTriggerWrapperWithDefaults

`func NewChangeEventTriggerWrapperWithDefaults() *ChangeEventTriggerWrapper`

NewChangeEventTriggerWrapperWithDefaults instantiates a new ChangeEventTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChangeEventTrigger

`func (o *ChangeEventTriggerWrapper) GetChangeEventTrigger() map[string]interface{}`

GetChangeEventTrigger returns the ChangeEventTrigger field if non-nil, zero value otherwise.

### GetChangeEventTriggerOk

`func (o *ChangeEventTriggerWrapper) GetChangeEventTriggerOk() (*map[string]interface{}, bool)`

GetChangeEventTriggerOk returns a tuple with the ChangeEventTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeEventTrigger

`func (o *ChangeEventTriggerWrapper) SetChangeEventTrigger(v map[string]interface{})`

SetChangeEventTrigger sets ChangeEventTrigger field to given value.


### GetStartStepNames

`func (o *ChangeEventTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *ChangeEventTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *ChangeEventTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *ChangeEventTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


