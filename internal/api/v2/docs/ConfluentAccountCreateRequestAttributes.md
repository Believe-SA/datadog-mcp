# ConfluentAccountCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The API key associated with your Confluent account. | 
**ApiSecret** | **string** | The API secret associated with your Confluent account. | 
**Resources** | Pointer to [**[]ConfluentAccountResourceAttributes**](ConfluentAccountResourceAttributes.md) | A list of Confluent resources associated with the Confluent account. | [optional] 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentAccountCreateRequestAttributes

`func NewConfluentAccountCreateRequestAttributes(apiKey string, apiSecret string, ) *ConfluentAccountCreateRequestAttributes`

NewConfluentAccountCreateRequestAttributes instantiates a new ConfluentAccountCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountCreateRequestAttributesWithDefaults

`func NewConfluentAccountCreateRequestAttributesWithDefaults() *ConfluentAccountCreateRequestAttributes`

NewConfluentAccountCreateRequestAttributesWithDefaults instantiates a new ConfluentAccountCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *ConfluentAccountCreateRequestAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *ConfluentAccountCreateRequestAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *ConfluentAccountCreateRequestAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetApiSecret

`func (o *ConfluentAccountCreateRequestAttributes) GetApiSecret() string`

GetApiSecret returns the ApiSecret field if non-nil, zero value otherwise.

### GetApiSecretOk

`func (o *ConfluentAccountCreateRequestAttributes) GetApiSecretOk() (*string, bool)`

GetApiSecretOk returns a tuple with the ApiSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiSecret

`func (o *ConfluentAccountCreateRequestAttributes) SetApiSecret(v string)`

SetApiSecret sets ApiSecret field to given value.


### GetResources

`func (o *ConfluentAccountCreateRequestAttributes) GetResources() []ConfluentAccountResourceAttributes`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *ConfluentAccountCreateRequestAttributes) GetResourcesOk() (*[]ConfluentAccountResourceAttributes, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *ConfluentAccountCreateRequestAttributes) SetResources(v []ConfluentAccountResourceAttributes)`

SetResources sets Resources field to given value.

### HasResources

`func (o *ConfluentAccountCreateRequestAttributes) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetTags

`func (o *ConfluentAccountCreateRequestAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentAccountCreateRequestAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentAccountCreateRequestAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentAccountCreateRequestAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


