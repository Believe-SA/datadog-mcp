# OktaAccountUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**OktaAccountUpdateRequestAttributes**](OktaAccountUpdateRequestAttributes.md) |  | [optional] 
**Type** | Pointer to [**OktaAccountType**](OktaAccountType.md) |  | [optional] [default to OKTA_ACCOUNTS]

## Methods

### NewOktaAccountUpdateRequestData

`func NewOktaAccountUpdateRequestData() *OktaAccountUpdateRequestData`

NewOktaAccountUpdateRequestData instantiates a new OktaAccountUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAccountUpdateRequestDataWithDefaults

`func NewOktaAccountUpdateRequestDataWithDefaults() *OktaAccountUpdateRequestData`

NewOktaAccountUpdateRequestDataWithDefaults instantiates a new OktaAccountUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OktaAccountUpdateRequestData) GetAttributes() OktaAccountUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OktaAccountUpdateRequestData) GetAttributesOk() (*OktaAccountUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OktaAccountUpdateRequestData) SetAttributes(v OktaAccountUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OktaAccountUpdateRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *OktaAccountUpdateRequestData) GetType() OktaAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAccountUpdateRequestData) GetTypeOk() (*OktaAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAccountUpdateRequestData) SetType(v OktaAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *OktaAccountUpdateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


