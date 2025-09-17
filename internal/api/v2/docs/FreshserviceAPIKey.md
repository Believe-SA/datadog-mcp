# FreshserviceAPIKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The &#x60;FreshserviceAPIKey&#x60; &#x60;api_key&#x60;. | 
**Domain** | **string** | The &#x60;FreshserviceAPIKey&#x60; &#x60;domain&#x60;. | 
**Type** | [**FreshserviceAPIKeyType**](FreshserviceAPIKeyType.md) |  | 

## Methods

### NewFreshserviceAPIKey

`func NewFreshserviceAPIKey(apiKey string, domain string, type_ FreshserviceAPIKeyType, ) *FreshserviceAPIKey`

NewFreshserviceAPIKey instantiates a new FreshserviceAPIKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFreshserviceAPIKeyWithDefaults

`func NewFreshserviceAPIKeyWithDefaults() *FreshserviceAPIKey`

NewFreshserviceAPIKeyWithDefaults instantiates a new FreshserviceAPIKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *FreshserviceAPIKey) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *FreshserviceAPIKey) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *FreshserviceAPIKey) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetDomain

`func (o *FreshserviceAPIKey) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *FreshserviceAPIKey) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *FreshserviceAPIKey) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetType

`func (o *FreshserviceAPIKey) GetType() FreshserviceAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FreshserviceAPIKey) GetTypeOk() (*FreshserviceAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FreshserviceAPIKey) SetType(v FreshserviceAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


