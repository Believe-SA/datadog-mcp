# EscalationPolicyData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EscalationPolicyDataAttributes**](EscalationPolicyDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Specifies the unique identifier of the escalation policy. | [optional] 
**Relationships** | Pointer to [**EscalationPolicyDataRelationships**](EscalationPolicyDataRelationships.md) |  | [optional] 
**Type** | [**EscalationPolicyDataType**](EscalationPolicyDataType.md) |  | [default to POLICIES]

## Methods

### NewEscalationPolicyData

`func NewEscalationPolicyData(type_ EscalationPolicyDataType, ) *EscalationPolicyData`

NewEscalationPolicyData instantiates a new EscalationPolicyData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyDataWithDefaults

`func NewEscalationPolicyDataWithDefaults() *EscalationPolicyData`

NewEscalationPolicyDataWithDefaults instantiates a new EscalationPolicyData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EscalationPolicyData) GetAttributes() EscalationPolicyDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EscalationPolicyData) GetAttributesOk() (*EscalationPolicyDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EscalationPolicyData) SetAttributes(v EscalationPolicyDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EscalationPolicyData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EscalationPolicyData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EscalationPolicyData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *EscalationPolicyData) GetRelationships() EscalationPolicyDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *EscalationPolicyData) GetRelationshipsOk() (*EscalationPolicyDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *EscalationPolicyData) SetRelationships(v EscalationPolicyDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *EscalationPolicyData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyData) GetType() EscalationPolicyDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyData) GetTypeOk() (*EscalationPolicyDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyData) SetType(v EscalationPolicyDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


