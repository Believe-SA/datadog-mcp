# CaseTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CaseTrigger** | [**CaseTrigger**](CaseTrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewCaseTriggerWrapper

`func NewCaseTriggerWrapper(caseTrigger CaseTrigger, ) *CaseTriggerWrapper`

NewCaseTriggerWrapper instantiates a new CaseTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseTriggerWrapperWithDefaults

`func NewCaseTriggerWrapperWithDefaults() *CaseTriggerWrapper`

NewCaseTriggerWrapperWithDefaults instantiates a new CaseTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCaseTrigger

`func (o *CaseTriggerWrapper) GetCaseTrigger() CaseTrigger`

GetCaseTrigger returns the CaseTrigger field if non-nil, zero value otherwise.

### GetCaseTriggerOk

`func (o *CaseTriggerWrapper) GetCaseTriggerOk() (*CaseTrigger, bool)`

GetCaseTriggerOk returns a tuple with the CaseTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaseTrigger

`func (o *CaseTriggerWrapper) SetCaseTrigger(v CaseTrigger)`

SetCaseTrigger sets CaseTrigger field to given value.


### GetStartStepNames

`func (o *CaseTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *CaseTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *CaseTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *CaseTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


