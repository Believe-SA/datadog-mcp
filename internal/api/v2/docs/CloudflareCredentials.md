# CloudflareCredentials

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | **string** | The &#x60;CloudflareAPIToken&#x60; &#x60;api_token&#x60;. | 
**Type** | [**CloudflareGlobalAPITokenType**](CloudflareGlobalAPITokenType.md) |  | 
**AuthEmail** | **string** | The &#x60;CloudflareGlobalAPIToken&#x60; &#x60;auth_email&#x60;. | 
**GlobalApiKey** | **string** | The &#x60;CloudflareGlobalAPIToken&#x60; &#x60;global_api_key&#x60;. | 

## Methods

### NewCloudflareCredentials

`func NewCloudflareCredentials(apiToken string, type_ CloudflareGlobalAPITokenType, authEmail string, globalApiKey string, ) *CloudflareCredentials`

NewCloudflareCredentials instantiates a new CloudflareCredentials object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareCredentialsWithDefaults

`func NewCloudflareCredentialsWithDefaults() *CloudflareCredentials`

NewCloudflareCredentialsWithDefaults instantiates a new CloudflareCredentials object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *CloudflareCredentials) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *CloudflareCredentials) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *CloudflareCredentials) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.


### GetType

`func (o *CloudflareCredentials) GetType() CloudflareGlobalAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareCredentials) GetTypeOk() (*CloudflareGlobalAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareCredentials) SetType(v CloudflareGlobalAPITokenType)`

SetType sets Type field to given value.


### GetAuthEmail

`func (o *CloudflareCredentials) GetAuthEmail() string`

GetAuthEmail returns the AuthEmail field if non-nil, zero value otherwise.

### GetAuthEmailOk

`func (o *CloudflareCredentials) GetAuthEmailOk() (*string, bool)`

GetAuthEmailOk returns a tuple with the AuthEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthEmail

`func (o *CloudflareCredentials) SetAuthEmail(v string)`

SetAuthEmail sets AuthEmail field to given value.


### GetGlobalApiKey

`func (o *CloudflareCredentials) GetGlobalApiKey() string`

GetGlobalApiKey returns the GlobalApiKey field if non-nil, zero value otherwise.

### GetGlobalApiKeyOk

`func (o *CloudflareCredentials) GetGlobalApiKeyOk() (*string, bool)`

GetGlobalApiKeyOk returns a tuple with the GlobalApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalApiKey

`func (o *CloudflareCredentials) SetGlobalApiKey(v string)`

SetGlobalApiKey sets GlobalApiKey field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


