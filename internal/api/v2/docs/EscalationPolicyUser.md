# EscalationPolicyUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EscalationPolicyUserAttributes**](EscalationPolicyUserAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique user identifier. | [optional] 
**Type** | [**EscalationPolicyUserType**](EscalationPolicyUserType.md) |  | [default to USERS]

## Methods

### NewEscalationPolicyUser

`func NewEscalationPolicyUser(type_ EscalationPolicyUserType, ) *EscalationPolicyUser`

NewEscalationPolicyUser instantiates a new EscalationPolicyUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyUserWithDefaults

`func NewEscalationPolicyUserWithDefaults() *EscalationPolicyUser`

NewEscalationPolicyUserWithDefaults instantiates a new EscalationPolicyUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EscalationPolicyUser) GetAttributes() EscalationPolicyUserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EscalationPolicyUser) GetAttributesOk() (*EscalationPolicyUserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EscalationPolicyUser) SetAttributes(v EscalationPolicyUserAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EscalationPolicyUser) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EscalationPolicyUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EscalationPolicyUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EscalationPolicyUser) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EscalationPolicyUser) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *EscalationPolicyUser) GetType() EscalationPolicyUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EscalationPolicyUser) GetTypeOk() (*EscalationPolicyUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EscalationPolicyUser) SetType(v EscalationPolicyUserType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


