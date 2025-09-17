# ConfluentAccountUpdateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The API key associated with your Confluent account. | 
**ApiSecret** | **string** | The API secret associated with your Confluent account. | 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentAccountUpdateRequestAttributes

`func NewConfluentAccountUpdateRequestAttributes(apiKey string, apiSecret string, ) *ConfluentAccountUpdateRequestAttributes`

NewConfluentAccountUpdateRequestAttributes instantiates a new ConfluentAccountUpdateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountUpdateRequestAttributesWithDefaults

`func NewConfluentAccountUpdateRequestAttributesWithDefaults() *ConfluentAccountUpdateRequestAttributes`

NewConfluentAccountUpdateRequestAttributesWithDefaults instantiates a new ConfluentAccountUpdateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *ConfluentAccountUpdateRequestAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *ConfluentAccountUpdateRequestAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *ConfluentAccountUpdateRequestAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetApiSecret

`func (o *ConfluentAccountUpdateRequestAttributes) GetApiSecret() string`

GetApiSecret returns the ApiSecret field if non-nil, zero value otherwise.

### GetApiSecretOk

`func (o *ConfluentAccountUpdateRequestAttributes) GetApiSecretOk() (*string, bool)`

GetApiSecretOk returns a tuple with the ApiSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiSecret

`func (o *ConfluentAccountUpdateRequestAttributes) SetApiSecret(v string)`

SetApiSecret sets ApiSecret field to given value.


### GetTags

`func (o *ConfluentAccountUpdateRequestAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentAccountUpdateRequestAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentAccountUpdateRequestAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentAccountUpdateRequestAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


