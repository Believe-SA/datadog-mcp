# OktaAccountAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | Pointer to **string** | The API key of the Okta account. | [optional] 
**AuthMethod** | **string** | The authorization method for an Okta account. | 
**ClientId** | Pointer to **string** | The Client ID of an Okta app integration. | [optional] 
**ClientSecret** | Pointer to **string** | The client secret of an Okta app integration. | [optional] 
**Domain** | **string** | The domain of the Okta account. | 
**Name** | **string** | The name of the Okta account. | 

## Methods

### NewOktaAccountAttributes

`func NewOktaAccountAttributes(authMethod string, domain string, name string, ) *OktaAccountAttributes`

NewOktaAccountAttributes instantiates a new OktaAccountAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAccountAttributesWithDefaults

`func NewOktaAccountAttributesWithDefaults() *OktaAccountAttributes`

NewOktaAccountAttributesWithDefaults instantiates a new OktaAccountAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *OktaAccountAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *OktaAccountAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *OktaAccountAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *OktaAccountAttributes) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### GetAuthMethod

`func (o *OktaAccountAttributes) GetAuthMethod() string`

GetAuthMethod returns the AuthMethod field if non-nil, zero value otherwise.

### GetAuthMethodOk

`func (o *OktaAccountAttributes) GetAuthMethodOk() (*string, bool)`

GetAuthMethodOk returns a tuple with the AuthMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthMethod

`func (o *OktaAccountAttributes) SetAuthMethod(v string)`

SetAuthMethod sets AuthMethod field to given value.


### GetClientId

`func (o *OktaAccountAttributes) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *OktaAccountAttributes) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *OktaAccountAttributes) SetClientId(v string)`

SetClientId sets ClientId field to given value.

### HasClientId

`func (o *OktaAccountAttributes) HasClientId() bool`

HasClientId returns a boolean if a field has been set.

### GetClientSecret

`func (o *OktaAccountAttributes) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *OktaAccountAttributes) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *OktaAccountAttributes) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.

### HasClientSecret

`func (o *OktaAccountAttributes) HasClientSecret() bool`

HasClientSecret returns a boolean if a field has been set.

### GetDomain

`func (o *OktaAccountAttributes) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *OktaAccountAttributes) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *OktaAccountAttributes) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetName

`func (o *OktaAccountAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OktaAccountAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OktaAccountAttributes) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


