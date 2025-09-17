# OktaAPIToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | **string** | The &#x60;OktaAPIToken&#x60; &#x60;api_token&#x60;. | 
**Domain** | **string** | The &#x60;OktaAPIToken&#x60; &#x60;domain&#x60;. | 
**Type** | [**OktaAPITokenType**](OktaAPITokenType.md) |  | 

## Methods

### NewOktaAPIToken

`func NewOktaAPIToken(apiToken string, domain string, type_ OktaAPITokenType, ) *OktaAPIToken`

NewOktaAPIToken instantiates a new OktaAPIToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAPITokenWithDefaults

`func NewOktaAPITokenWithDefaults() *OktaAPIToken`

NewOktaAPITokenWithDefaults instantiates a new OktaAPIToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *OktaAPIToken) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *OktaAPIToken) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *OktaAPIToken) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.


### GetDomain

`func (o *OktaAPIToken) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *OktaAPIToken) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *OktaAPIToken) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetType

`func (o *OktaAPIToken) GetType() OktaAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAPIToken) GetTypeOk() (*OktaAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAPIToken) SetType(v OktaAPITokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


