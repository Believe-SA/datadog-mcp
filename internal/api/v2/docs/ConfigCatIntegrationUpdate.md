# ConfigCatIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**ConfigCatSDKKeyUpdate**](ConfigCatSDKKeyUpdate.md) |  | [optional] 
**Type** | [**ConfigCatIntegrationType**](ConfigCatIntegrationType.md) |  | 

## Methods

### NewConfigCatIntegrationUpdate

`func NewConfigCatIntegrationUpdate(type_ ConfigCatIntegrationType, ) *ConfigCatIntegrationUpdate`

NewConfigCatIntegrationUpdate instantiates a new ConfigCatIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfigCatIntegrationUpdateWithDefaults

`func NewConfigCatIntegrationUpdateWithDefaults() *ConfigCatIntegrationUpdate`

NewConfigCatIntegrationUpdateWithDefaults instantiates a new ConfigCatIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ConfigCatIntegrationUpdate) GetCredentials() ConfigCatSDKKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ConfigCatIntegrationUpdate) GetCredentialsOk() (*ConfigCatSDKKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ConfigCatIntegrationUpdate) SetCredentials(v ConfigCatSDKKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *ConfigCatIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *ConfigCatIntegrationUpdate) GetType() ConfigCatIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfigCatIntegrationUpdate) GetTypeOk() (*ConfigCatIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfigCatIntegrationUpdate) SetType(v ConfigCatIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


