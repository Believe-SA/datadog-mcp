# EscalationPolicyUpdateRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Specifies the name of the escalation policy. | 
**ResolvePageOnPolicyEnd** | Pointer to **bool** | Indicates whether the page is automatically resolved when the policy ends. | [optional] 
**Retries** | Pointer to **int64** | Specifies how many times the escalation sequence is retried if there is no response. | [optional] 
**Steps** | [**[]EscalationPolicyUpdateRequestDataAttributesStepsItems**](EscalationPolicyUpdateRequestDataAttributesStepsItems.md) | A list of escalation steps, each defining assignment, escalation timeout, and targets. | 

## Methods

### NewEscalationPolicyUpdateRequestDataAttributes

`func NewEscalationPolicyUpdateRequestDataAttributes(name string, steps []EscalationPolicyUpdateRequestDataAttributesStepsItems, ) *EscalationPolicyUpdateRequestDataAttributes`

NewEscalationPolicyUpdateRequestDataAttributes instantiates a new EscalationPolicyUpdateRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyUpdateRequestDataAttributesWithDefaults

`func NewEscalationPolicyUpdateRequestDataAttributesWithDefaults() *EscalationPolicyUpdateRequestDataAttributes`

NewEscalationPolicyUpdateRequestDataAttributesWithDefaults instantiates a new EscalationPolicyUpdateRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EscalationPolicyUpdateRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetResolvePageOnPolicyEnd

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetResolvePageOnPolicyEnd() bool`

GetResolvePageOnPolicyEnd returns the ResolvePageOnPolicyEnd field if non-nil, zero value otherwise.

### GetResolvePageOnPolicyEndOk

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetResolvePageOnPolicyEndOk() (*bool, bool)`

GetResolvePageOnPolicyEndOk returns a tuple with the ResolvePageOnPolicyEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvePageOnPolicyEnd

`func (o *EscalationPolicyUpdateRequestDataAttributes) SetResolvePageOnPolicyEnd(v bool)`

SetResolvePageOnPolicyEnd sets ResolvePageOnPolicyEnd field to given value.

### HasResolvePageOnPolicyEnd

`func (o *EscalationPolicyUpdateRequestDataAttributes) HasResolvePageOnPolicyEnd() bool`

HasResolvePageOnPolicyEnd returns a boolean if a field has been set.

### GetRetries

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetRetries() int64`

GetRetries returns the Retries field if non-nil, zero value otherwise.

### GetRetriesOk

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetRetriesOk() (*int64, bool)`

GetRetriesOk returns a tuple with the Retries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetries

`func (o *EscalationPolicyUpdateRequestDataAttributes) SetRetries(v int64)`

SetRetries sets Retries field to given value.

### HasRetries

`func (o *EscalationPolicyUpdateRequestDataAttributes) HasRetries() bool`

HasRetries returns a boolean if a field has been set.

### GetSteps

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetSteps() []EscalationPolicyUpdateRequestDataAttributesStepsItems`

GetSteps returns the Steps field if non-nil, zero value otherwise.

### GetStepsOk

`func (o *EscalationPolicyUpdateRequestDataAttributes) GetStepsOk() (*[]EscalationPolicyUpdateRequestDataAttributesStepsItems, bool)`

GetStepsOk returns a tuple with the Steps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSteps

`func (o *EscalationPolicyUpdateRequestDataAttributes) SetSteps(v []EscalationPolicyUpdateRequestDataAttributesStepsItems)`

SetSteps sets Steps field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


