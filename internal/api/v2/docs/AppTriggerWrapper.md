# AppTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppTrigger** | **map[string]interface{}** | Trigger a workflow from an App. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewAppTriggerWrapper

`func NewAppTriggerWrapper(appTrigger map[string]interface{}, ) *AppTriggerWrapper`

NewAppTriggerWrapper instantiates a new AppTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppTriggerWrapperWithDefaults

`func NewAppTriggerWrapperWithDefaults() *AppTriggerWrapper`

NewAppTriggerWrapperWithDefaults instantiates a new AppTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppTrigger

`func (o *AppTriggerWrapper) GetAppTrigger() map[string]interface{}`

GetAppTrigger returns the AppTrigger field if non-nil, zero value otherwise.

### GetAppTriggerOk

`func (o *AppTriggerWrapper) GetAppTriggerOk() (*map[string]interface{}, bool)`

GetAppTriggerOk returns a tuple with the AppTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppTrigger

`func (o *AppTriggerWrapper) SetAppTrigger(v map[string]interface{})`

SetAppTrigger sets AppTrigger field to given value.


### GetStartStepNames

`func (o *AppTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *AppTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *AppTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *AppTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


