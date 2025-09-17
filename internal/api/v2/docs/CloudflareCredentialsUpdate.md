# CloudflareCredentialsUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | Pointer to **string** | The &#x60;CloudflareAPITokenUpdate&#x60; &#x60;api_token&#x60;. | [optional] 
**Type** | [**CloudflareGlobalAPITokenType**](CloudflareGlobalAPITokenType.md) |  | 
**AuthEmail** | Pointer to **string** | The &#x60;CloudflareGlobalAPITokenUpdate&#x60; &#x60;auth_email&#x60;. | [optional] 
**GlobalApiKey** | Pointer to **string** | The &#x60;CloudflareGlobalAPITokenUpdate&#x60; &#x60;global_api_key&#x60;. | [optional] 

## Methods

### NewCloudflareCredentialsUpdate

`func NewCloudflareCredentialsUpdate(type_ CloudflareGlobalAPITokenType, ) *CloudflareCredentialsUpdate`

NewCloudflareCredentialsUpdate instantiates a new CloudflareCredentialsUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareCredentialsUpdateWithDefaults

`func NewCloudflareCredentialsUpdateWithDefaults() *CloudflareCredentialsUpdate`

NewCloudflareCredentialsUpdateWithDefaults instantiates a new CloudflareCredentialsUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *CloudflareCredentialsUpdate) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *CloudflareCredentialsUpdate) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *CloudflareCredentialsUpdate) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *CloudflareCredentialsUpdate) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### GetType

`func (o *CloudflareCredentialsUpdate) GetType() CloudflareGlobalAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareCredentialsUpdate) GetTypeOk() (*CloudflareGlobalAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareCredentialsUpdate) SetType(v CloudflareGlobalAPITokenType)`

SetType sets Type field to given value.


### GetAuthEmail

`func (o *CloudflareCredentialsUpdate) GetAuthEmail() string`

GetAuthEmail returns the AuthEmail field if non-nil, zero value otherwise.

### GetAuthEmailOk

`func (o *CloudflareCredentialsUpdate) GetAuthEmailOk() (*string, bool)`

GetAuthEmailOk returns a tuple with the AuthEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthEmail

`func (o *CloudflareCredentialsUpdate) SetAuthEmail(v string)`

SetAuthEmail sets AuthEmail field to given value.

### HasAuthEmail

`func (o *CloudflareCredentialsUpdate) HasAuthEmail() bool`

HasAuthEmail returns a boolean if a field has been set.

### GetGlobalApiKey

`func (o *CloudflareCredentialsUpdate) GetGlobalApiKey() string`

GetGlobalApiKey returns the GlobalApiKey field if non-nil, zero value otherwise.

### GetGlobalApiKeyOk

`func (o *CloudflareCredentialsUpdate) GetGlobalApiKeyOk() (*string, bool)`

GetGlobalApiKeyOk returns a tuple with the GlobalApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalApiKey

`func (o *CloudflareCredentialsUpdate) SetGlobalApiKey(v string)`

SetGlobalApiKey sets GlobalApiKey field to given value.

### HasGlobalApiKey

`func (o *CloudflareCredentialsUpdate) HasGlobalApiKey() bool`

HasGlobalApiKey returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


