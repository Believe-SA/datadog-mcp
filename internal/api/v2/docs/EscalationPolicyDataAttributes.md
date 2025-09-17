# EscalationPolicyDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Specifies the name of the escalation policy. | 
**ResolvePageOnPolicyEnd** | Pointer to **bool** | Indicates whether the page is automatically resolved when the policy ends. | [optional] 
**Retries** | Pointer to **int64** | Specifies how many times the escalation sequence is retried if there is no response. | [optional] 

## Methods

### NewEscalationPolicyDataAttributes

`func NewEscalationPolicyDataAttributes(name string, ) *EscalationPolicyDataAttributes`

NewEscalationPolicyDataAttributes instantiates a new EscalationPolicyDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyDataAttributesWithDefaults

`func NewEscalationPolicyDataAttributesWithDefaults() *EscalationPolicyDataAttributes`

NewEscalationPolicyDataAttributesWithDefaults instantiates a new EscalationPolicyDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EscalationPolicyDataAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EscalationPolicyDataAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EscalationPolicyDataAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetResolvePageOnPolicyEnd

`func (o *EscalationPolicyDataAttributes) GetResolvePageOnPolicyEnd() bool`

GetResolvePageOnPolicyEnd returns the ResolvePageOnPolicyEnd field if non-nil, zero value otherwise.

### GetResolvePageOnPolicyEndOk

`func (o *EscalationPolicyDataAttributes) GetResolvePageOnPolicyEndOk() (*bool, bool)`

GetResolvePageOnPolicyEndOk returns a tuple with the ResolvePageOnPolicyEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvePageOnPolicyEnd

`func (o *EscalationPolicyDataAttributes) SetResolvePageOnPolicyEnd(v bool)`

SetResolvePageOnPolicyEnd sets ResolvePageOnPolicyEnd field to given value.

### HasResolvePageOnPolicyEnd

`func (o *EscalationPolicyDataAttributes) HasResolvePageOnPolicyEnd() bool`

HasResolvePageOnPolicyEnd returns a boolean if a field has been set.

### GetRetries

`func (o *EscalationPolicyDataAttributes) GetRetries() int64`

GetRetries returns the Retries field if non-nil, zero value otherwise.

### GetRetriesOk

`func (o *EscalationPolicyDataAttributes) GetRetriesOk() (*int64, bool)`

GetRetriesOk returns a tuple with the Retries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetries

`func (o *EscalationPolicyDataAttributes) SetRetries(v int64)`

SetRetries sets Retries field to given value.

### HasRetries

`func (o *EscalationPolicyDataAttributes) HasRetries() bool`

HasRetries returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


