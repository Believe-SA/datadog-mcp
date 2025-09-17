# EscalationPolicyUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**EscalationPolicyUpdateRequestDataAttributes**](EscalationPolicyUpdateRequestDataAttributes.md) |  | 
**Id** | **string** | Specifies the unique identifier of the escalation policy being updated. | 
**Relationships** | Pointer to [**EscalationPolicyUpdateRequestDataRelationships**](EscalationPolicyUpdateRequestDataRelationships.md) |  | [optional] 
**Type** | [**EscalationPolicyUpdateRequestDataType**](EscalationPolicyUpdateRequestDataType.md) |  | [default to POLICIES]

## Methods

### NewEscalationPolicyUpdateRequestData

`func NewEscalationPolicyUpdateRequestData(attributes EscalationPolicyUpdateRequestDataAttributes, id string, type_ EscalationPolicyUpdateRequestDataType, ) *EscalationPolicyUpdateRequestData`

NewEscalationPolicyUpdateRequestData instantiates a new EscalationPolicyUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyUpdateRequestDataWithDefaults

`func NewEscalationPolicyUpdateRequestDataWithDefaults() *EscalationPolicyUpdateRequestData`

NewEscalationPolicyUpdateRequestDataWithDefaults instantiates a new EscalationPolicyUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EscalationPolicyUpdateRequestData) GetAttributes() EscalationPolicyUpdateRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EscalationPolicyUpdateRequestData) GetAttributesOk() (*EscalationPolicyUpdateRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EscalationPolicyUpdateRequestData) SetAttributes(v EscalationPolicyUpdateRequestDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *EscalationPolicyUpdateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyUpdateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyUpdateRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *EscalationPolicyUpdateRequestData) GetRelationships() EscalationPolicyUpdateRequestDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *EscalationPolicyUpdateRequestData) GetRelationshipsOk() (*EscalationPolicyUpdateRequestDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *EscalationPolicyUpdateRequestData) SetRelationships(v EscalationPolicyUpdateRequestDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *EscalationPolicyUpdateRequestData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyUpdateRequestData) GetType() EscalationPolicyUpdateRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyUpdateRequestData) GetTypeOk() (*EscalationPolicyUpdateRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyUpdateRequestData) SetType(v EscalationPolicyUpdateRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


