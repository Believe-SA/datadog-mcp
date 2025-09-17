# OktaAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OktaAccountAttributes**](OktaAccountAttributes.md) |  | 
**Id** | Pointer to **string** | The ID of the Okta account, a UUID hash of the account name. | [optional] 
**Type** | [**OktaAccountType**](OktaAccountType.md) |  | [default to OKTA_ACCOUNTS]

## Methods

### NewOktaAccount

`func NewOktaAccount(attributes OktaAccountAttributes, type_ OktaAccountType, ) *OktaAccount`

NewOktaAccount instantiates a new OktaAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAccountWithDefaults

`func NewOktaAccountWithDefaults() *OktaAccount`

NewOktaAccountWithDefaults instantiates a new OktaAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OktaAccount) GetAttributes() OktaAccountAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OktaAccount) GetAttributesOk() (*OktaAccountAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OktaAccount) SetAttributes(v OktaAccountAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *OktaAccount) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OktaAccount) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OktaAccount) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OktaAccount) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *OktaAccount) GetType() OktaAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAccount) GetTypeOk() (*OktaAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAccount) SetType(v OktaAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


