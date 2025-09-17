# EscalationPolicyStepAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignment** | Pointer to [**EscalationPolicyStepAttributesAssignment**](EscalationPolicyStepAttributesAssignment.md) |  | [optional] 
**EscalateAfterSeconds** | Pointer to **int64** | Specifies how many seconds to wait before escalating to the next step. | [optional] 

## Methods

### NewEscalationPolicyStepAttributes

`func NewEscalationPolicyStepAttributes() *EscalationPolicyStepAttributes`

NewEscalationPolicyStepAttributes instantiates a new EscalationPolicyStepAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyStepAttributesWithDefaults

`func NewEscalationPolicyStepAttributesWithDefaults() *EscalationPolicyStepAttributes`

NewEscalationPolicyStepAttributesWithDefaults instantiates a new EscalationPolicyStepAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignment

`func (o *EscalationPolicyStepAttributes) GetAssignment() EscalationPolicyStepAttributesAssignment`

GetAssignment returns the Assignment field if non-nil, zero value otherwise.

### GetAssignmentOk

`func (o *EscalationPolicyStepAttributes) GetAssignmentOk() (*EscalationPolicyStepAttributesAssignment, bool)`

GetAssignmentOk returns a tuple with the Assignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignment

`func (o *EscalationPolicyStepAttributes) SetAssignment(v EscalationPolicyStepAttributesAssignment)`

SetAssignment sets Assignment field to given value.

### HasAssignment

`func (o *EscalationPolicyStepAttributes) HasAssignment() bool`

HasAssignment returns a boolean if a field has been set.

### GetEscalateAfterSeconds

`func (o *EscalationPolicyStepAttributes) GetEscalateAfterSeconds() int64`

GetEscalateAfterSeconds returns the EscalateAfterSeconds field if non-nil, zero value otherwise.

### GetEscalateAfterSecondsOk

`func (o *EscalationPolicyStepAttributes) GetEscalateAfterSecondsOk() (*int64, bool)`

GetEscalateAfterSecondsOk returns a tuple with the EscalateAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEscalateAfterSeconds

`func (o *EscalationPolicyStepAttributes) SetEscalateAfterSeconds(v int64)`

SetEscalateAfterSeconds sets EscalateAfterSeconds field to given value.

### HasEscalateAfterSeconds

`func (o *EscalationPolicyStepAttributes) HasEscalateAfterSeconds() bool`

HasEscalateAfterSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


