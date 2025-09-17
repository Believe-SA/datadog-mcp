# EscalationPolicyCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**EscalationPolicyCreateRequestDataAttributes**](EscalationPolicyCreateRequestDataAttributes.md) |  | 
**Relationships** | Pointer to [**EscalationPolicyCreateRequestDataRelationships**](EscalationPolicyCreateRequestDataRelationships.md) |  | [optional] 
**Type** | [**EscalationPolicyCreateRequestDataType**](EscalationPolicyCreateRequestDataType.md) |  | [default to POLICIES]

## Methods

### NewEscalationPolicyCreateRequestData

`func NewEscalationPolicyCreateRequestData(attributes EscalationPolicyCreateRequestDataAttributes, type_ EscalationPolicyCreateRequestDataType, ) *EscalationPolicyCreateRequestData`

NewEscalationPolicyCreateRequestData instantiates a new EscalationPolicyCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyCreateRequestDataWithDefaults

`func NewEscalationPolicyCreateRequestDataWithDefaults() *EscalationPolicyCreateRequestData`

NewEscalationPolicyCreateRequestDataWithDefaults instantiates a new EscalationPolicyCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EscalationPolicyCreateRequestData) GetAttributes() EscalationPolicyCreateRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EscalationPolicyCreateRequestData) GetAttributesOk() (*EscalationPolicyCreateRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EscalationPolicyCreateRequestData) SetAttributes(v EscalationPolicyCreateRequestDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *EscalationPolicyCreateRequestData) GetRelationships() EscalationPolicyCreateRequestDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *EscalationPolicyCreateRequestData) GetRelationshipsOk() (*EscalationPolicyCreateRequestDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *EscalationPolicyCreateRequestData) SetRelationships(v EscalationPolicyCreateRequestDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *EscalationPolicyCreateRequestData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyCreateRequestData) GetType() EscalationPolicyCreateRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyCreateRequestData) GetTypeOk() (*EscalationPolicyCreateRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyCreateRequestData) SetType(v EscalationPolicyCreateRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


