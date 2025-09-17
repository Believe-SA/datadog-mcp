# APITriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiTrigger** | [**APITrigger**](APITrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewAPITriggerWrapper

`func NewAPITriggerWrapper(apiTrigger APITrigger, ) *APITriggerWrapper`

NewAPITriggerWrapper instantiates a new APITriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPITriggerWrapperWithDefaults

`func NewAPITriggerWrapperWithDefaults() *APITriggerWrapper`

NewAPITriggerWrapperWithDefaults instantiates a new APITriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiTrigger

`func (o *APITriggerWrapper) GetApiTrigger() APITrigger`

GetApiTrigger returns the ApiTrigger field if non-nil, zero value otherwise.

### GetApiTriggerOk

`func (o *APITriggerWrapper) GetApiTriggerOk() (*APITrigger, bool)`

GetApiTriggerOk returns a tuple with the ApiTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiTrigger

`func (o *APITriggerWrapper) SetApiTrigger(v APITrigger)`

SetApiTrigger sets ApiTrigger field to given value.


### GetStartStepNames

`func (o *APITriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *APITriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *APITriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *APITriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


