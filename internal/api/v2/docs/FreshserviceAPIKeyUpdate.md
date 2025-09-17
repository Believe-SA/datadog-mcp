# FreshserviceAPIKeyUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | Pointer to **string** | The &#x60;FreshserviceAPIKeyUpdate&#x60; &#x60;api_key&#x60;. | [optional] 
**Domain** | Pointer to **string** | The &#x60;FreshserviceAPIKeyUpdate&#x60; &#x60;domain&#x60;. | [optional] 
**Type** | [**FreshserviceAPIKeyType**](FreshserviceAPIKeyType.md) |  | 

## Methods

### NewFreshserviceAPIKeyUpdate

`func NewFreshserviceAPIKeyUpdate(type_ FreshserviceAPIKeyType, ) *FreshserviceAPIKeyUpdate`

NewFreshserviceAPIKeyUpdate instantiates a new FreshserviceAPIKeyUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFreshserviceAPIKeyUpdateWithDefaults

`func NewFreshserviceAPIKeyUpdateWithDefaults() *FreshserviceAPIKeyUpdate`

NewFreshserviceAPIKeyUpdateWithDefaults instantiates a new FreshserviceAPIKeyUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *FreshserviceAPIKeyUpdate) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *FreshserviceAPIKeyUpdate) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *FreshserviceAPIKeyUpdate) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *FreshserviceAPIKeyUpdate) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### GetDomain

`func (o *FreshserviceAPIKeyUpdate) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *FreshserviceAPIKeyUpdate) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *FreshserviceAPIKeyUpdate) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *FreshserviceAPIKeyUpdate) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetType

`func (o *FreshserviceAPIKeyUpdate) GetType() FreshserviceAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FreshserviceAPIKeyUpdate) GetTypeOk() (*FreshserviceAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FreshserviceAPIKeyUpdate) SetType(v FreshserviceAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


