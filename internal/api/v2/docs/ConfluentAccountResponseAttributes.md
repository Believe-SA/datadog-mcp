# ConfluentAccountResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The API key associated with your Confluent account. | 
**Resources** | Pointer to [**[]ConfluentResourceResponseAttributes**](ConfluentResourceResponseAttributes.md) | A list of Confluent resources associated with the Confluent account. | [optional] 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentAccountResponseAttributes

`func NewConfluentAccountResponseAttributes(apiKey string, ) *ConfluentAccountResponseAttributes`

NewConfluentAccountResponseAttributes instantiates a new ConfluentAccountResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountResponseAttributesWithDefaults

`func NewConfluentAccountResponseAttributesWithDefaults() *ConfluentAccountResponseAttributes`

NewConfluentAccountResponseAttributesWithDefaults instantiates a new ConfluentAccountResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *ConfluentAccountResponseAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *ConfluentAccountResponseAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *ConfluentAccountResponseAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetResources

`func (o *ConfluentAccountResponseAttributes) GetResources() []ConfluentResourceResponseAttributes`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *ConfluentAccountResponseAttributes) GetResourcesOk() (*[]ConfluentResourceResponseAttributes, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *ConfluentAccountResponseAttributes) SetResources(v []ConfluentResourceResponseAttributes)`

SetResources sets Resources field to given value.

### HasResources

`func (o *ConfluentAccountResponseAttributes) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetTags

`func (o *ConfluentAccountResponseAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentAccountResponseAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentAccountResponseAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentAccountResponseAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


