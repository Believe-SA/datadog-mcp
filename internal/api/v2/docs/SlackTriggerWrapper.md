# SlackTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SlackTrigger** | **map[string]interface{}** | Trigger a workflow from Slack. The workflow must be published. | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewSlackTriggerWrapper

`func NewSlackTriggerWrapper(slackTrigger map[string]interface{}, ) *SlackTriggerWrapper`

NewSlackTriggerWrapper instantiates a new SlackTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackTriggerWrapperWithDefaults

`func NewSlackTriggerWrapperWithDefaults() *SlackTriggerWrapper`

NewSlackTriggerWrapperWithDefaults instantiates a new SlackTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSlackTrigger

`func (o *SlackTriggerWrapper) GetSlackTrigger() map[string]interface{}`

GetSlackTrigger returns the SlackTrigger field if non-nil, zero value otherwise.

### GetSlackTriggerOk

`func (o *SlackTriggerWrapper) GetSlackTriggerOk() (*map[string]interface{}, bool)`

GetSlackTriggerOk returns a tuple with the SlackTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackTrigger

`func (o *SlackTriggerWrapper) SetSlackTrigger(v map[string]interface{})`

SetSlackTrigger sets SlackTrigger field to given value.


### GetStartStepNames

`func (o *SlackTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *SlackTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *SlackTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *SlackTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


