# EscalationPolicyStep

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EscalationPolicyStepAttributes**](EscalationPolicyStepAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Specifies the unique identifier of this escalation policy step. | [optional] 
**Relationships** | Pointer to [**EscalationPolicyStepRelationships**](EscalationPolicyStepRelationships.md) |  | [optional] 
**Type** | [**EscalationPolicyStepType**](EscalationPolicyStepType.md) |  | [default to STEPS]

## Methods

### NewEscalationPolicyStep

`func NewEscalationPolicyStep(type_ EscalationPolicyStepType, ) *EscalationPolicyStep`

NewEscalationPolicyStep instantiates a new EscalationPolicyStep object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyStepWithDefaults

`func NewEscalationPolicyStepWithDefaults() *EscalationPolicyStep`

NewEscalationPolicyStepWithDefaults instantiates a new EscalationPolicyStep object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EscalationPolicyStep) GetAttributes() EscalationPolicyStepAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EscalationPolicyStep) GetAttributesOk() (*EscalationPolicyStepAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EscalationPolicyStep) SetAttributes(v EscalationPolicyStepAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EscalationPolicyStep) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EscalationPolicyStep) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyStep) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyStep) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EscalationPolicyStep) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *EscalationPolicyStep) GetRelationships() EscalationPolicyStepRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *EscalationPolicyStep) GetRelationshipsOk() (*EscalationPolicyStepRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *EscalationPolicyStep) SetRelationships(v EscalationPolicyStepRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *EscalationPolicyStep) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyStep) GetType() EscalationPolicyStepType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyStep) GetTypeOk() (*EscalationPolicyStepType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyStep) SetType(v EscalationPolicyStepType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


