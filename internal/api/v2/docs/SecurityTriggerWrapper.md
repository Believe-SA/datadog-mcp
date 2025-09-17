# SecurityTriggerWrapper

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SecurityTrigger** | [**SecurityTrigger**](SecurityTrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 

## Methods

### NewSecurityTriggerWrapper

`func NewSecurityTriggerWrapper(securityTrigger SecurityTrigger, ) *SecurityTriggerWrapper`

NewSecurityTriggerWrapper instantiates a new SecurityTriggerWrapper object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityTriggerWrapperWithDefaults

`func NewSecurityTriggerWrapperWithDefaults() *SecurityTriggerWrapper`

NewSecurityTriggerWrapperWithDefaults instantiates a new SecurityTriggerWrapper object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSecurityTrigger

`func (o *SecurityTriggerWrapper) GetSecurityTrigger() SecurityTrigger`

GetSecurityTrigger returns the SecurityTrigger field if non-nil, zero value otherwise.

### GetSecurityTriggerOk

`func (o *SecurityTriggerWrapper) GetSecurityTriggerOk() (*SecurityTrigger, bool)`

GetSecurityTriggerOk returns a tuple with the SecurityTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurityTrigger

`func (o *SecurityTriggerWrapper) SetSecurityTrigger(v SecurityTrigger)`

SetSecurityTrigger sets SecurityTrigger field to given value.


### GetStartStepNames

`func (o *SecurityTriggerWrapper) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *SecurityTriggerWrapper) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *SecurityTriggerWrapper) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *SecurityTriggerWrapper) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


