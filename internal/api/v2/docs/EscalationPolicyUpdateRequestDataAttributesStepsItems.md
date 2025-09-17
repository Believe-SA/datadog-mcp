# EscalationPolicyUpdateRequestDataAttributesStepsItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignment** | Pointer to [**EscalationPolicyStepAttributesAssignment**](EscalationPolicyStepAttributesAssignment.md) |  | [optional] 
**EscalateAfterSeconds** | Pointer to **int64** | Defines how many seconds to wait before escalating to the next step. | [optional] 
**Id** | Pointer to **string** | Specifies the unique identifier of this step. | [optional] 
**Targets** | [**[]EscalationPolicyStepTarget**](EscalationPolicyStepTarget.md) | Specifies the collection of escalation targets for this step. | 

## Methods

### NewEscalationPolicyUpdateRequestDataAttributesStepsItems

`func NewEscalationPolicyUpdateRequestDataAttributesStepsItems(targets []EscalationPolicyStepTarget, ) *EscalationPolicyUpdateRequestDataAttributesStepsItems`

NewEscalationPolicyUpdateRequestDataAttributesStepsItems instantiates a new EscalationPolicyUpdateRequestDataAttributesStepsItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyUpdateRequestDataAttributesStepsItemsWithDefaults

`func NewEscalationPolicyUpdateRequestDataAttributesStepsItemsWithDefaults() *EscalationPolicyUpdateRequestDataAttributesStepsItems`

NewEscalationPolicyUpdateRequestDataAttributesStepsItemsWithDefaults instantiates a new EscalationPolicyUpdateRequestDataAttributesStepsItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignment

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetAssignment() EscalationPolicyStepAttributesAssignment`

GetAssignment returns the Assignment field if non-nil, zero value otherwise.

### GetAssignmentOk

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetAssignmentOk() (*EscalationPolicyStepAttributesAssignment, bool)`

GetAssignmentOk returns a tuple with the Assignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignment

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) SetAssignment(v EscalationPolicyStepAttributesAssignment)`

SetAssignment sets Assignment field to given value.

### HasAssignment

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) HasAssignment() bool`

HasAssignment returns a boolean if a field has been set.

### GetEscalateAfterSeconds

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetEscalateAfterSeconds() int64`

GetEscalateAfterSeconds returns the EscalateAfterSeconds field if non-nil, zero value otherwise.

### GetEscalateAfterSecondsOk

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetEscalateAfterSecondsOk() (*int64, bool)`

GetEscalateAfterSecondsOk returns a tuple with the EscalateAfterSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEscalateAfterSeconds

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) SetEscalateAfterSeconds(v int64)`

SetEscalateAfterSeconds sets EscalateAfterSeconds field to given value.

### HasEscalateAfterSeconds

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) HasEscalateAfterSeconds() bool`

HasEscalateAfterSeconds returns a boolean if a field has been set.

### GetId

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTargets

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetTargets() []EscalationPolicyStepTarget`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) GetTargetsOk() (*[]EscalationPolicyStepTarget, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *EscalationPolicyUpdateRequestDataAttributesStepsItems) SetTargets(v []EscalationPolicyStepTarget)`

SetTargets sets Targets field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


