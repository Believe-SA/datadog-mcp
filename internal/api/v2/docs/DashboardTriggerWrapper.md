# DashboardTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DashboardTrigger** | **map[string]interface{}** | Trigger a workflow from a Dashboard. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewDashboardTriggerWrapper

`func NewDashboardTriggerWrapper(dashboardTrigger map[string]interface{}, ) *DashboardTriggerWrapper`

NewDashboardTriggerWrapper instantiates a new DashboardTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardTriggerWrapperWithDefaults

`func NewDashboardTriggerWrapperWithDefaults() *DashboardTriggerWrapper`

NewDashboardTriggerWrapperWithDefaults instantiates a new DashboardTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDashboardTrigger

`func (o *DashboardTriggerWrapper) GetDashboardTrigger() map[string]interface{}`

GetDashboardTrigger returns the DashboardTrigger field if non-nil, zero value otherwise.

### GetDashboardTriggerOk

`func (o *DashboardTriggerWrapper) GetDashboardTriggerOk() (*map[string]interface{}, bool)`

GetDashboardTriggerOk returns a tuple with the DashboardTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardTrigger

`func (o *DashboardTriggerWrapper) SetDashboardTrigger(v map[string]interface{})`

SetDashboardTrigger sets DashboardTrigger field to given value.


### GetStartStepNames

`func (o *DashboardTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *DashboardTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *DashboardTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *DashboardTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


