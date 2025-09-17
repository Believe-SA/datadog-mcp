# GeminiIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**GeminiAPIKey**](GeminiAPIKey.md) |  | 
**Type** | [**GeminiIntegrationType**](GeminiIntegrationType.md) |  | 

## Methods

### NewGeminiIntegration

`func NewGeminiIntegration(credentials GeminiAPIKey, type_ GeminiIntegrationType, ) *GeminiIntegration`

NewGeminiIntegration instantiates a new GeminiIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGeminiIntegrationWithDefaults

`func NewGeminiIntegrationWithDefaults() *GeminiIntegration`

NewGeminiIntegrationWithDefaults instantiates a new GeminiIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GeminiIntegration) GetCredentials() GeminiAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GeminiIntegration) GetCredentialsOk() (*GeminiAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GeminiIntegration) SetCredentials(v GeminiAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *GeminiIntegration) GetType() GeminiIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GeminiIntegration) GetTypeOk() (*GeminiIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GeminiIntegration) SetType(v GeminiIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


