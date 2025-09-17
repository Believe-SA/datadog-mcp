# CloudflareAPITokenUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | Pointer to **string** | The &#x60;CloudflareAPITokenUpdate&#x60; &#x60;api_token&#x60;. | [optional] 
**Type** | [**CloudflareAPITokenType**](CloudflareAPITokenType.md) |  | 

## Methods

### NewCloudflareAPITokenUpdate

`func NewCloudflareAPITokenUpdate(type_ CloudflareAPITokenType, ) *CloudflareAPITokenUpdate`

NewCloudflareAPITokenUpdate instantiates a new CloudflareAPITokenUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareAPITokenUpdateWithDefaults

`func NewCloudflareAPITokenUpdateWithDefaults() *CloudflareAPITokenUpdate`

NewCloudflareAPITokenUpdateWithDefaults instantiates a new CloudflareAPITokenUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *CloudflareAPITokenUpdate) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *CloudflareAPITokenUpdate) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *CloudflareAPITokenUpdate) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *CloudflareAPITokenUpdate) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### GetType

`func (o *CloudflareAPITokenUpdate) GetType() CloudflareAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareAPITokenUpdate) GetTypeOk() (*CloudflareAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareAPITokenUpdate) SetType(v CloudflareAPITokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


