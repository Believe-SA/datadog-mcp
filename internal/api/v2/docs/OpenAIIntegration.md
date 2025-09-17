# OpenAIIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**OpenAIAPIKey**](OpenAIAPIKey.md) |  | 
**Type** | [**OpenAIIntegrationType**](OpenAIIntegrationType.md) |  | 

## Methods

### NewOpenAIIntegration

`func NewOpenAIIntegration(credentials OpenAIAPIKey, type_ OpenAIIntegrationType, ) *OpenAIIntegration`

NewOpenAIIntegration instantiates a new OpenAIIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAIIntegrationWithDefaults

`func NewOpenAIIntegrationWithDefaults() *OpenAIIntegration`

NewOpenAIIntegrationWithDefaults instantiates a new OpenAIIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *OpenAIIntegration) GetCredentials() OpenAIAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *OpenAIIntegration) GetCredentialsOk() (*OpenAIAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *OpenAIIntegration) SetCredentials(v OpenAIAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *OpenAIIntegration) GetType() OpenAIIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenAIIntegration) GetTypeOk() (*OpenAIIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenAIIntegration) SetType(v OpenAIIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


