# EscalationPolicyStepTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Specifies the unique identifier for this target. | [optional] 
**Type** | Pointer to [**EscalationPolicyStepTargetType**](EscalationPolicyStepTargetType.md) |  | [optional] 

## Methods

### NewEscalationPolicyStepTarget

`func NewEscalationPolicyStepTarget() *EscalationPolicyStepTarget`

NewEscalationPolicyStepTarget instantiates a new EscalationPolicyStepTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyStepTargetWithDefaults

`func NewEscalationPolicyStepTargetWithDefaults() *EscalationPolicyStepTarget`

NewEscalationPolicyStepTargetWithDefaults instantiates a new EscalationPolicyStepTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EscalationPolicyStepTarget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyStepTarget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyStepTarget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EscalationPolicyStepTarget) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyStepTarget) GetType() EscalationPolicyStepTargetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyStepTarget) GetTypeOk() (*EscalationPolicyStepTargetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyStepTarget) SetType(v EscalationPolicyStepTargetType)`

SetType sets Type field to given value.

### HasType

`func (o *EscalationPolicyStepTarget) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


