# CloudflareGlobalAPIToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthEmail** | **string** | The &#x60;CloudflareGlobalAPIToken&#x60; &#x60;auth_email&#x60;. | 
**GlobalApiKey** | **string** | The &#x60;CloudflareGlobalAPIToken&#x60; &#x60;global_api_key&#x60;. | 
**Type** | [**CloudflareGlobalAPITokenType**](CloudflareGlobalAPITokenType.md) |  | 

## Methods

### NewCloudflareGlobalAPIToken

`func NewCloudflareGlobalAPIToken(authEmail string, globalApiKey string, type_ CloudflareGlobalAPITokenType, ) *CloudflareGlobalAPIToken`

NewCloudflareGlobalAPIToken instantiates a new CloudflareGlobalAPIToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareGlobalAPITokenWithDefaults

`func NewCloudflareGlobalAPITokenWithDefaults() *CloudflareGlobalAPIToken`

NewCloudflareGlobalAPITokenWithDefaults instantiates a new CloudflareGlobalAPIToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthEmail

`func (o *CloudflareGlobalAPIToken) GetAuthEmail() string`

GetAuthEmail returns the AuthEmail field if non-nil, zero value otherwise.

### GetAuthEmailOk

`func (o *CloudflareGlobalAPIToken) GetAuthEmailOk() (*string, bool)`

GetAuthEmailOk returns a tuple with the AuthEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthEmail

`func (o *CloudflareGlobalAPIToken) SetAuthEmail(v string)`

SetAuthEmail sets AuthEmail field to given value.


### GetGlobalApiKey

`func (o *CloudflareGlobalAPIToken) GetGlobalApiKey() string`

GetGlobalApiKey returns the GlobalApiKey field if non-nil, zero value otherwise.

### GetGlobalApiKeyOk

`func (o *CloudflareGlobalAPIToken) GetGlobalApiKeyOk() (*string, bool)`

GetGlobalApiKeyOk returns a tuple with the GlobalApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalApiKey

`func (o *CloudflareGlobalAPIToken) SetGlobalApiKey(v string)`

SetGlobalApiKey sets GlobalApiKey field to given value.


### GetType

`func (o *CloudflareGlobalAPIToken) GetType() CloudflareGlobalAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareGlobalAPIToken) GetTypeOk() (*CloudflareGlobalAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareGlobalAPIToken) SetType(v CloudflareGlobalAPITokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


