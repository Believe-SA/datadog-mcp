# GeminiIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**GeminiAPIKeyUpdate**](GeminiAPIKeyUpdate.md) |  | [optional] 
**Type** | [**GeminiIntegrationType**](GeminiIntegrationType.md) |  | 

## Methods

### NewGeminiIntegrationUpdate

`func NewGeminiIntegrationUpdate(type_ GeminiIntegrationType, ) *GeminiIntegrationUpdate`

NewGeminiIntegrationUpdate instantiates a new GeminiIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGeminiIntegrationUpdateWithDefaults

`func NewGeminiIntegrationUpdateWithDefaults() *GeminiIntegrationUpdate`

NewGeminiIntegrationUpdateWithDefaults instantiates a new GeminiIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GeminiIntegrationUpdate) GetCredentials() GeminiAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GeminiIntegrationUpdate) GetCredentialsOk() (*GeminiAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GeminiIntegrationUpdate) SetCredentials(v GeminiAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *GeminiIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *GeminiIntegrationUpdate) GetType() GeminiIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GeminiIntegrationUpdate) GetTypeOk() (*GeminiIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GeminiIntegrationUpdate) SetType(v GeminiIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


