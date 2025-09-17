# EscalationPolicyCreateRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Specifies the name for the new escalation policy. | 
**ResolvePageOnPolicyEnd** | Pointer to **bool** | Indicates whether the page is automatically resolved when the policy ends. | [optional] 
**Retries** | Pointer to **int64** | Specifies how many times the escalation sequence is retried if there is no response. | [optional] 
**Steps** | [**[]EscalationPolicyCreateRequestDataAttributesStepsItems**](EscalationPolicyCreateRequestDataAttributesStepsItems.md) | A list of escalation steps, each defining assignment, escalation timeout, and targets for the new policy. | 

## Methods

### NewEscalationPolicyCreateRequestDataAttributes

`func NewEscalationPolicyCreateRequestDataAttributes(name string, steps []EscalationPolicyCreateRequestDataAttributesStepsItems, ) *EscalationPolicyCreateRequestDataAttributes`

NewEscalationPolicyCreateRequestDataAttributes instantiates a new EscalationPolicyCreateRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyCreateRequestDataAttributesWithDefaults

`func NewEscalationPolicyCreateRequestDataAttributesWithDefaults() *EscalationPolicyCreateRequestDataAttributes`

NewEscalationPolicyCreateRequestDataAttributesWithDefaults instantiates a new EscalationPolicyCreateRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EscalationPolicyCreateRequestDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EscalationPolicyCreateRequestDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EscalationPolicyCreateRequestDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetResolvePageOnPolicyEnd

`func (o *EscalationPolicyCreateRequestDataAttributes) GetResolvePageOnPolicyEnd() bool`

GetResolvePageOnPolicyEnd returns the ResolvePageOnPolicyEnd field if non-nil, zero value otherwise.

### GetResolvePageOnPolicyEndOk

`func (o *EscalationPolicyCreateRequestDataAttributes) GetResolvePageOnPolicyEndOk() (*bool, bool)`

GetResolvePageOnPolicyEndOk returns a tuple with the ResolvePageOnPolicyEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvePageOnPolicyEnd

`func (o *EscalationPolicyCreateRequestDataAttributes) SetResolvePageOnPolicyEnd(v bool)`

SetResolvePageOnPolicyEnd sets ResolvePageOnPolicyEnd field to given value.

### HasResolvePageOnPolicyEnd

`func (o *EscalationPolicyCreateRequestDataAttributes) HasResolvePageOnPolicyEnd() bool`

HasResolvePageOnPolicyEnd returns a boolean if a field has been set.

### GetRetries

`func (o *EscalationPolicyCreateRequestDataAttributes) GetRetries() int64`

GetRetries returns the Retries field if non-nil, zero value otherwise.

### GetRetriesOk

`func (o *EscalationPolicyCreateRequestDataAttributes) GetRetriesOk() (*int64, bool)`

GetRetriesOk returns a tuple with the Retries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetries

`func (o *EscalationPolicyCreateRequestDataAttributes) SetRetries(v int64)`

SetRetries sets Retries field to given value.

### HasRetries

`func (o *EscalationPolicyCreateRequestDataAttributes) HasRetries() bool`

HasRetries returns a boolean if a field has been set.

### GetSteps

`func (o *EscalationPolicyCreateRequestDataAttributes) GetSteps() []EscalationPolicyCreateRequestDataAttributesStepsItems`

GetSteps returns the Steps field if non-nil, zero value otherwise.

### GetStepsOk

`func (o *EscalationPolicyCreateRequestDataAttributes) GetStepsOk() (*[]EscalationPolicyCreateRequestDataAttributesStepsItems, bool)`

GetStepsOk returns a tuple with the Steps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSteps

`func (o *EscalationPolicyCreateRequestDataAttributes) SetSteps(v []EscalationPolicyCreateRequestDataAttributesStepsItems)`

SetSteps sets Steps field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


