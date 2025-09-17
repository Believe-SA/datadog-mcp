# FastlyAPIKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The &#x60;FastlyAPIKey&#x60; &#x60;api_key&#x60;. | 
**Type** | [**FastlyAPIKeyType**](FastlyAPIKeyType.md) |  | 

## Methods

### NewFastlyAPIKey

`func NewFastlyAPIKey(apiKey string, type_ FastlyAPIKeyType, ) *FastlyAPIKey`

NewFastlyAPIKey instantiates a new FastlyAPIKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyAPIKeyWithDefaults

`func NewFastlyAPIKeyWithDefaults() *FastlyAPIKey`

NewFastlyAPIKeyWithDefaults instantiates a new FastlyAPIKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *FastlyAPIKey) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *FastlyAPIKey) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *FastlyAPIKey) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetType

`func (o *FastlyAPIKey) GetType() FastlyAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FastlyAPIKey) GetTypeOk() (*FastlyAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FastlyAPIKey) SetType(v FastlyAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


