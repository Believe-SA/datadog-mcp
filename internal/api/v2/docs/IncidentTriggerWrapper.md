# IncidentTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IncidentTrigger** | [**IncidentTrigger**](IncidentTrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewIncidentTriggerWrapper

`func NewIncidentTriggerWrapper(incidentTrigger IncidentTrigger, ) *IncidentTriggerWrapper`

NewIncidentTriggerWrapper instantiates a new IncidentTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTriggerWrapperWithDefaults

`func NewIncidentTriggerWrapperWithDefaults() *IncidentTriggerWrapper`

NewIncidentTriggerWrapperWithDefaults instantiates a new IncidentTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncidentTrigger

`func (o *IncidentTriggerWrapper) GetIncidentTrigger() IncidentTrigger`

GetIncidentTrigger returns the IncidentTrigger field if non-nil, zero value otherwise.

### GetIncidentTriggerOk

`func (o *IncidentTriggerWrapper) GetIncidentTriggerOk() (*IncidentTrigger, bool)`

GetIncidentTriggerOk returns a tuple with the IncidentTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidentTrigger

`func (o *IncidentTriggerWrapper) SetIncidentTrigger(v IncidentTrigger)`

SetIncidentTrigger sets IncidentTrigger field to given value.


### GetStartStepNames

`func (o *IncidentTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *IncidentTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *IncidentTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *IncidentTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


