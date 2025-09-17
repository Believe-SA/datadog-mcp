# DatabaseMonitoringTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DatabaseMonitoringTrigger** | **map[string]interface{}** | Trigger a workflow from Database Monitoring. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewDatabaseMonitoringTriggerWrapper

`func NewDatabaseMonitoringTriggerWrapper(databaseMonitoringTrigger map[string]interface{}, ) *DatabaseMonitoringTriggerWrapper`

NewDatabaseMonitoringTriggerWrapper instantiates a new DatabaseMonitoringTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatabaseMonitoringTriggerWrapperWithDefaults

`func NewDatabaseMonitoringTriggerWrapperWithDefaults() *DatabaseMonitoringTriggerWrapper`

NewDatabaseMonitoringTriggerWrapperWithDefaults instantiates a new DatabaseMonitoringTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatabaseMonitoringTrigger

`func (o *DatabaseMonitoringTriggerWrapper) GetDatabaseMonitoringTrigger() map[string]interface{}`

GetDatabaseMonitoringTrigger returns the DatabaseMonitoringTrigger field if non-nil, zero value otherwise.

### GetDatabaseMonitoringTriggerOk

`func (o *DatabaseMonitoringTriggerWrapper) GetDatabaseMonitoringTriggerOk() (*map[string]interface{}, bool)`

GetDatabaseMonitoringTriggerOk returns a tuple with the DatabaseMonitoringTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseMonitoringTrigger

`func (o *DatabaseMonitoringTriggerWrapper) SetDatabaseMonitoringTrigger(v map[string]interface{})`

SetDatabaseMonitoringTrigger sets DatabaseMonitoringTrigger field to given value.


### GetStartStepNames

`func (o *DatabaseMonitoringTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *DatabaseMonitoringTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *DatabaseMonitoringTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *DatabaseMonitoringTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


