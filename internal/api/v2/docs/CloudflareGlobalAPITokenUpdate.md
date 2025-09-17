# CloudflareGlobalAPITokenUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthEmail** | Pointer to **string** | The &#x60;CloudflareGlobalAPITokenUpdate&#x60; &#x60;auth_email&#x60;. | [optional] 
**GlobalApiKey** | Pointer to **string** | The &#x60;CloudflareGlobalAPITokenUpdate&#x60; &#x60;global_api_key&#x60;. | [optional] 
**Type** | [**CloudflareGlobalAPITokenType**](CloudflareGlobalAPITokenType.md) |  | 

## Methods

### NewCloudflareGlobalAPITokenUpdate

`func NewCloudflareGlobalAPITokenUpdate(type_ CloudflareGlobalAPITokenType, ) *CloudflareGlobalAPITokenUpdate`

NewCloudflareGlobalAPITokenUpdate instantiates a new CloudflareGlobalAPITokenUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareGlobalAPITokenUpdateWithDefaults

`func NewCloudflareGlobalAPITokenUpdateWithDefaults() *CloudflareGlobalAPITokenUpdate`

NewCloudflareGlobalAPITokenUpdateWithDefaults instantiates a new CloudflareGlobalAPITokenUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthEmail

`func (o *CloudflareGlobalAPITokenUpdate) GetAuthEmail() string`

GetAuthEmail returns the AuthEmail field if non-nil, zero value otherwise.

### GetAuthEmailOk

`func (o *CloudflareGlobalAPITokenUpdate) GetAuthEmailOk() (*string, bool)`

GetAuthEmailOk returns a tuple with the AuthEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthEmail

`func (o *CloudflareGlobalAPITokenUpdate) SetAuthEmail(v string)`

SetAuthEmail sets AuthEmail field to given value.

### HasAuthEmail

`func (o *CloudflareGlobalAPITokenUpdate) HasAuthEmail() bool`

HasAuthEmail returns a boolean if a field has been set.

### GetGlobalApiKey

`func (o *CloudflareGlobalAPITokenUpdate) GetGlobalApiKey() string`

GetGlobalApiKey returns the GlobalApiKey field if non-nil, zero value otherwise.

### GetGlobalApiKeyOk

`func (o *CloudflareGlobalAPITokenUpdate) GetGlobalApiKeyOk() (*string, bool)`

GetGlobalApiKeyOk returns a tuple with the GlobalApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalApiKey

`func (o *CloudflareGlobalAPITokenUpdate) SetGlobalApiKey(v string)`

SetGlobalApiKey sets GlobalApiKey field to given value.

### HasGlobalApiKey

`func (o *CloudflareGlobalAPITokenUpdate) HasGlobalApiKey() bool`

HasGlobalApiKey returns a boolean if a field has been set.

### GetType

`func (o *CloudflareGlobalAPITokenUpdate) GetType() CloudflareGlobalAPITokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudflareGlobalAPITokenUpdate) GetTypeOk() (*CloudflareGlobalAPITokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudflareGlobalAPITokenUpdate) SetType(v CloudflareGlobalAPITokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


