# SplitAPIKeyUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | Pointer to **string** | The &#x60;SplitAPIKeyUpdate&#x60; &#x60;api_key&#x60;. | [optional] 
**Type** | [**SplitAPIKeyType**](SplitAPIKeyType.md) |  | 

## Methods

### NewSplitAPIKeyUpdate

`func NewSplitAPIKeyUpdate(type_ SplitAPIKeyType, ) *SplitAPIKeyUpdate`

NewSplitAPIKeyUpdate instantiates a new SplitAPIKeyUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplitAPIKeyUpdateWithDefaults

`func NewSplitAPIKeyUpdateWithDefaults() *SplitAPIKeyUpdate`

NewSplitAPIKeyUpdateWithDefaults instantiates a new SplitAPIKeyUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *SplitAPIKeyUpdate) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *SplitAPIKeyUpdate) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *SplitAPIKeyUpdate) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *SplitAPIKeyUpdate) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### GetType

`func (o *SplitAPIKeyUpdate) GetType() SplitAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SplitAPIKeyUpdate) GetTypeOk() (*SplitAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SplitAPIKeyUpdate) SetType(v SplitAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


