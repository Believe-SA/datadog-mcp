# AnthropicIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**AnthropicAPIKeyUpdate**](AnthropicAPIKeyUpdate.md) |  | [optional] 
**Type** | [**AnthropicIntegrationType**](AnthropicIntegrationType.md) |  | 

## Methods

### NewAnthropicIntegrationUpdate

`func NewAnthropicIntegrationUpdate(type_ AnthropicIntegrationType, ) *AnthropicIntegrationUpdate`

NewAnthropicIntegrationUpdate instantiates a new AnthropicIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnthropicIntegrationUpdateWithDefaults

`func NewAnthropicIntegrationUpdateWithDefaults() *AnthropicIntegrationUpdate`

NewAnthropicIntegrationUpdateWithDefaults instantiates a new AnthropicIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AnthropicIntegrationUpdate) GetCredentials() AnthropicAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AnthropicIntegrationUpdate) GetCredentialsOk() (*AnthropicAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AnthropicIntegrationUpdate) SetCredentials(v AnthropicAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *AnthropicIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *AnthropicIntegrationUpdate) GetType() AnthropicIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AnthropicIntegrationUpdate) GetTypeOk() (*AnthropicIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AnthropicIntegrationUpdate) SetType(v AnthropicIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


