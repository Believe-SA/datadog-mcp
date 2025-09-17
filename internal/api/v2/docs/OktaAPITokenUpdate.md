# OktaAPITokenUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | Pointer to **string** | The &#x60;OktaAPITokenUpdate&#x60; &#x60;api_token&#x60;. | [optional] 
**Domain** | Pointer to **string** | The &#x60;OktaAPITokenUpdate&#x60; &#x60;domain&#x60;. | [optional] 
**Type** | [**OktaAPITokenType**](OktaAPITokenType.md) |  | 

## Methods

### NewOktaAPITokenUpdate

`func NewOktaAPITokenUpdate(type_ OktaAPITokenType, ) *OktaAPITokenUpdate`

NewOktaAPITokenUpdate instantiates a new OktaAPITokenUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAPITokenUpdateWithDefaults

`func NewOktaAPITokenUpdateWithDefaults() *OktaAPITokenUpdate`

NewOktaAPITokenUpdateWithDefaults instantiates a new OktaAPITokenUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *OktaAPITokenUpdate) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *OktaAPITokenUpdate) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *OktaAPITokenUpdate) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *OktaAPITokenUpdate) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### GetDomain

`func (o *OktaAPITokenUpdate) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *OktaAPITokenUpdate) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *OktaAPITokenUpdate) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *OktaAPITokenUpdate) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetType

`func (o *OktaAPITokenUpdate) GetType() OktaAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAPITokenUpdate) GetTypeOk() (*OktaAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAPITokenUpdate) SetType(v OktaAPITokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


