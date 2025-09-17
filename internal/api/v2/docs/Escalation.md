# Escalation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier of the escalation step. | [optional] 
**Relationships** | Pointer to [**EscalationRelationships**](EscalationRelationships.md) |  | [optional] 
**Type** | [**EscalationType**](EscalationType.md) |  | [default to ESCALATION_POLICY_STEPS]

## Methods

### NewEscalation

`func NewEscalation(type_ EscalationType, ) *Escalation`

NewEscalation instantiates a new Escalation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationWithDefaults

`func NewEscalationWithDefaults() *Escalation`

NewEscalationWithDefaults instantiates a new Escalation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Escalation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Escalation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Escalation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Escalation) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *Escalation) GetRelationships() EscalationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *Escalation) GetRelationshipsOk() (*EscalationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *Escalation) SetRelationships(v EscalationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *Escalation) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *Escalation) GetType() EscalationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Escalation) GetTypeOk() (*EscalationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Escalation) SetType(v EscalationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


