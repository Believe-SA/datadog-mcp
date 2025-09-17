# EscalationPolicyDataRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Steps** | [**EscalationPolicyDataRelationshipsSteps**](EscalationPolicyDataRelationshipsSteps.md) |  | 
**Teams** | Pointer to [**DataRelationshipsTeams**](DataRelationshipsTeams.md) |  | [optional] 

## Methods

### NewEscalationPolicyDataRelationships

`func NewEscalationPolicyDataRelationships(steps EscalationPolicyDataRelationshipsSteps, ) *EscalationPolicyDataRelationships`

NewEscalationPolicyDataRelationships instantiates a new EscalationPolicyDataRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyDataRelationshipsWithDefaults

`func NewEscalationPolicyDataRelationshipsWithDefaults() *EscalationPolicyDataRelationships`

NewEscalationPolicyDataRelationshipsWithDefaults instantiates a new EscalationPolicyDataRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSteps

`func (o *EscalationPolicyDataRelationships) GetSteps() EscalationPolicyDataRelationshipsSteps`

GetSteps returns the Steps field if non-nil, zero value otherwise.

### GetStepsOk

`func (o *EscalationPolicyDataRelationships) GetStepsOk() (*EscalationPolicyDataRelationshipsSteps, bool)`

GetStepsOk returns a tuple with the Steps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSteps

`func (o *EscalationPolicyDataRelationships) SetSteps(v EscalationPolicyDataRelationshipsSteps)`

SetSteps sets Steps field to given value.


### GetTeams

`func (o *EscalationPolicyDataRelationships) GetTeams() DataRelationshipsTeams`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *EscalationPolicyDataRelationships) GetTeamsOk() (*DataRelationshipsTeams, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *EscalationPolicyDataRelationships) SetTeams(v DataRelationshipsTeams)`

SetTeams sets Teams field to given value.

### HasTeams

`func (o *EscalationPolicyDataRelationships) HasTeams() bool`

HasTeams returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


