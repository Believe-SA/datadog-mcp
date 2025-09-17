# ConfigCatIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**ConfigCatSDKKey**](ConfigCatSDKKey.md) |  | 
**Type** | [**ConfigCatIntegrationType**](ConfigCatIntegrationType.md) |  | 

## Methods

### NewConfigCatIntegration

`func NewConfigCatIntegration(credentials ConfigCatSDKKey, type_ ConfigCatIntegrationType, ) *ConfigCatIntegration`

NewConfigCatIntegration instantiates a new ConfigCatIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfigCatIntegrationWithDefaults

`func NewConfigCatIntegrationWithDefaults() *ConfigCatIntegration`

NewConfigCatIntegrationWithDefaults instantiates a new ConfigCatIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ConfigCatIntegration) GetCredentials() ConfigCatSDKKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ConfigCatIntegration) GetCredentialsOk() (*ConfigCatSDKKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ConfigCatIntegration) SetCredentials(v ConfigCatSDKKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *ConfigCatIntegration) GetType() ConfigCatIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfigCatIntegration) GetTypeOk() (*ConfigCatIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfigCatIntegration) SetType(v ConfigCatIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


