# OktaAccountResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**OktaAccountAttributes**](OktaAccountAttributes.md) |  | 
**Id** | **string** | The ID of the Okta account, a UUID hash of the account name. | 
**Type** | [**OktaAccountType**](OktaAccountType.md) |  | [default to OKTA_ACCOUNTS]

## Methods

### NewOktaAccountResponseData

`func NewOktaAccountResponseData(attributes OktaAccountAttributes, id string, type_ OktaAccountType, ) *OktaAccountResponseData`

NewOktaAccountResponseData instantiates a new OktaAccountResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAccountResponseDataWithDefaults

`func NewOktaAccountResponseDataWithDefaults() *OktaAccountResponseData`

NewOktaAccountResponseDataWithDefaults instantiates a new OktaAccountResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OktaAccountResponseData) GetAttributes() OktaAccountAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OktaAccountResponseData) GetAttributesOk() (*OktaAccountAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OktaAccountResponseData) SetAttributes(v OktaAccountAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *OktaAccountResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OktaAccountResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OktaAccountResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *OktaAccountResponseData) GetType() OktaAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAccountResponseData) GetTypeOk() (*OktaAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAccountResponseData) SetType(v OktaAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


