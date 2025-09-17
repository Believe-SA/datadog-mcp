# SelfServiceTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SelfServiceTrigger** | **map[string]interface{}** | Trigger a workflow from Self Service. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewSelfServiceTriggerWrapper

`func NewSelfServiceTriggerWrapper(selfServiceTrigger map[string]interface{}, ) *SelfServiceTriggerWrapper`

NewSelfServiceTriggerWrapper instantiates a new SelfServiceTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSelfServiceTriggerWrapperWithDefaults

`func NewSelfServiceTriggerWrapperWithDefaults() *SelfServiceTriggerWrapper`

NewSelfServiceTriggerWrapperWithDefaults instantiates a new SelfServiceTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelfServiceTrigger

`func (o *SelfServiceTriggerWrapper) GetSelfServiceTrigger() map[string]interface{}`

GetSelfServiceTrigger returns the SelfServiceTrigger field if non-nil, zero value otherwise.

### GetSelfServiceTriggerOk

`func (o *SelfServiceTriggerWrapper) GetSelfServiceTriggerOk() (*map[string]interface{}, bool)`

GetSelfServiceTriggerOk returns a tuple with the SelfServiceTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfServiceTrigger

`func (o *SelfServiceTriggerWrapper) SetSelfServiceTrigger(v map[string]interface{})`

SetSelfServiceTrigger sets SelfServiceTrigger field to given value.


### GetStartStepNames

`func (o *SelfServiceTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *SelfServiceTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *SelfServiceTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *SelfServiceTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


