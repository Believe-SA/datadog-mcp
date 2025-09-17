# AnthropicIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**AnthropicAPIKey**](AnthropicAPIKey.md) |  | 
**Type** | [**AnthropicIntegrationType**](AnthropicIntegrationType.md) |  | 

## Methods

### NewAnthropicIntegration

`func NewAnthropicIntegration(credentials AnthropicAPIKey, type_ AnthropicIntegrationType, ) *AnthropicIntegration`

NewAnthropicIntegration instantiates a new AnthropicIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnthropicIntegrationWithDefaults

`func NewAnthropicIntegrationWithDefaults() *AnthropicIntegration`

NewAnthropicIntegrationWithDefaults instantiates a new AnthropicIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AnthropicIntegration) GetCredentials() AnthropicAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AnthropicIntegration) GetCredentialsOk() (*AnthropicAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AnthropicIntegration) SetCredentials(v AnthropicAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *AnthropicIntegration) GetType() AnthropicIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AnthropicIntegration) GetTypeOk() (*AnthropicIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AnthropicIntegration) SetType(v AnthropicIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


