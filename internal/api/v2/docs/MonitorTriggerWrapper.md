# MonitorTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MonitorTrigger** | [**MonitorTrigger**](MonitorTrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewMonitorTriggerWrapper

`func NewMonitorTriggerWrapper(monitorTrigger MonitorTrigger, ) *MonitorTriggerWrapper`

NewMonitorTriggerWrapper instantiates a new MonitorTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorTriggerWrapperWithDefaults

`func NewMonitorTriggerWrapperWithDefaults() *MonitorTriggerWrapper`

NewMonitorTriggerWrapperWithDefaults instantiates a new MonitorTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonitorTrigger

`func (o *MonitorTriggerWrapper) GetMonitorTrigger() MonitorTrigger`

GetMonitorTrigger returns the MonitorTrigger field if non-nil, zero value otherwise.

### GetMonitorTriggerOk

`func (o *MonitorTriggerWrapper) GetMonitorTriggerOk() (*MonitorTrigger, bool)`

GetMonitorTriggerOk returns a tuple with the MonitorTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorTrigger

`func (o *MonitorTriggerWrapper) SetMonitorTrigger(v MonitorTrigger)`

SetMonitorTrigger sets MonitorTrigger field to given value.


### GetStartStepNames

`func (o *MonitorTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *MonitorTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *MonitorTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *MonitorTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


