# ScheduleTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScheduleTrigger** | [**ScheduleTrigger**](ScheduleTrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewScheduleTriggerWrapper

`func NewScheduleTriggerWrapper(scheduleTrigger ScheduleTrigger, ) *ScheduleTriggerWrapper`

NewScheduleTriggerWrapper instantiates a new ScheduleTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleTriggerWrapperWithDefaults

`func NewScheduleTriggerWrapperWithDefaults() *ScheduleTriggerWrapper`

NewScheduleTriggerWrapperWithDefaults instantiates a new ScheduleTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduleTrigger

`func (o *ScheduleTriggerWrapper) GetScheduleTrigger() ScheduleTrigger`

GetScheduleTrigger returns the ScheduleTrigger field if non-nil, zero value otherwise.

### GetScheduleTriggerOk

`func (o *ScheduleTriggerWrapper) GetScheduleTriggerOk() (*ScheduleTrigger, bool)`

GetScheduleTriggerOk returns a tuple with the ScheduleTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleTrigger

`func (o *ScheduleTriggerWrapper) SetScheduleTrigger(v ScheduleTrigger)`

SetScheduleTrigger sets ScheduleTrigger field to given value.


### GetStartStepNames

`func (o *ScheduleTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *ScheduleTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *ScheduleTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *ScheduleTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


