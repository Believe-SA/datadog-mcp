# ConfigCatSDKKeyUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiPassword** | Pointer to **string** | The &#x60;ConfigCatSDKKeyUpdate&#x60; &#x60;api_password&#x60;. | [optional] 
**ApiUsername** | Pointer to **string** | The &#x60;ConfigCatSDKKeyUpdate&#x60; &#x60;api_username&#x60;. | [optional] 
**SdkKey** | Pointer to **string** | The &#x60;ConfigCatSDKKeyUpdate&#x60; &#x60;sdk_key&#x60;. | [optional] 
**Type** | [**ConfigCatSDKKeyType**](ConfigCatSDKKeyType.md) |  | 

## Methods

### NewConfigCatSDKKeyUpdate

`func NewConfigCatSDKKeyUpdate(type_ ConfigCatSDKKeyType, ) *ConfigCatSDKKeyUpdate`

NewConfigCatSDKKeyUpdate instantiates a new ConfigCatSDKKeyUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfigCatSDKKeyUpdateWithDefaults

`func NewConfigCatSDKKeyUpdateWithDefaults() *ConfigCatSDKKeyUpdate`

NewConfigCatSDKKeyUpdateWithDefaults instantiates a new ConfigCatSDKKeyUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiPassword

`func (o *ConfigCatSDKKeyUpdate) GetApiPassword() string`

GetApiPassword returns the ApiPassword field if non-nil, zero value otherwise.

### GetApiPasswordOk

`func (o *ConfigCatSDKKeyUpdate) GetApiPasswordOk() (*string, bool)`

GetApiPasswordOk returns a tuple with the ApiPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiPassword

`func (o *ConfigCatSDKKeyUpdate) SetApiPassword(v string)`

SetApiPassword sets ApiPassword field to given value.

### HasApiPassword

`func (o *ConfigCatSDKKeyUpdate) HasApiPassword() bool`

HasApiPassword returns a boolean if a field has been set.

### GetApiUsername

`func (o *ConfigCatSDKKeyUpdate) GetApiUsername() string`

GetApiUsername returns the ApiUsername field if non-nil, zero value otherwise.

### GetApiUsernameOk

`func (o *ConfigCatSDKKeyUpdate) GetApiUsernameOk() (*string, bool)`

GetApiUsernameOk returns a tuple with the ApiUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiUsername

`func (o *ConfigCatSDKKeyUpdate) SetApiUsername(v string)`

SetApiUsername sets ApiUsername field to given value.

### HasApiUsername

`func (o *ConfigCatSDKKeyUpdate) HasApiUsername() bool`

HasApiUsername returns a boolean if a field has been set.

### GetSdkKey

`func (o *ConfigCatSDKKeyUpdate) GetSdkKey() string`

GetSdkKey returns the SdkKey field if non-nil, zero value otherwise.

### GetSdkKeyOk

`func (o *ConfigCatSDKKeyUpdate) GetSdkKeyOk() (*string, bool)`

GetSdkKeyOk returns a tuple with the SdkKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSdkKey

`func (o *ConfigCatSDKKeyUpdate) SetSdkKey(v string)`

SetSdkKey sets SdkKey field to given value.

### HasSdkKey

`func (o *ConfigCatSDKKeyUpdate) HasSdkKey() bool`

HasSdkKey returns a boolean if a field has been set.

### GetType

`func (o *ConfigCatSDKKeyUpdate) GetType() ConfigCatSDKKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfigCatSDKKeyUpdate) GetTypeOk() (*ConfigCatSDKKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfigCatSDKKeyUpdate) SetType(v ConfigCatSDKKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


