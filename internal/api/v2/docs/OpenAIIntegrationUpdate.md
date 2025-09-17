# OpenAIIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**OpenAIAPIKeyUpdate**](OpenAIAPIKeyUpdate.md) |  | [optional] 
**Type** | [**OpenAIIntegrationType**](OpenAIIntegrationType.md) |  | 

## Methods

### NewOpenAIIntegrationUpdate

`func NewOpenAIIntegrationUpdate(type_ OpenAIIntegrationType, ) *OpenAIIntegrationUpdate`

NewOpenAIIntegrationUpdate instantiates a new OpenAIIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAIIntegrationUpdateWithDefaults

`func NewOpenAIIntegrationUpdateWithDefaults() *OpenAIIntegrationUpdate`

NewOpenAIIntegrationUpdateWithDefaults instantiates a new OpenAIIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *OpenAIIntegrationUpdate) GetCredentials() OpenAIAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *OpenAIIntegrationUpdate) GetCredentialsOk() (*OpenAIAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *OpenAIIntegrationUpdate) SetCredentials(v OpenAIAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *OpenAIIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *OpenAIIntegrationUpdate) GetType() OpenAIIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenAIIntegrationUpdate) GetTypeOk() (*OpenAIIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenAIIntegrationUpdate) SetType(v OpenAIIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


