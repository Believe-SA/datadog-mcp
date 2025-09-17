# ClickupIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**ClickupAPIKeyUpdate**](ClickupAPIKeyUpdate.md) |  | [optional] 
**Type** | [**ClickupIntegrationType**](ClickupIntegrationType.md) |  | 

## Methods

### NewClickupIntegrationUpdate

`func NewClickupIntegrationUpdate(type_ ClickupIntegrationType, ) *ClickupIntegrationUpdate`

NewClickupIntegrationUpdate instantiates a new ClickupIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClickupIntegrationUpdateWithDefaults

`func NewClickupIntegrationUpdateWithDefaults() *ClickupIntegrationUpdate`

NewClickupIntegrationUpdateWithDefaults instantiates a new ClickupIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ClickupIntegrationUpdate) GetCredentials() ClickupAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ClickupIntegrationUpdate) GetCredentialsOk() (*ClickupAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ClickupIntegrationUpdate) SetCredentials(v ClickupAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *ClickupIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *ClickupIntegrationUpdate) GetType() ClickupIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ClickupIntegrationUpdate) GetTypeOk() (*ClickupIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ClickupIntegrationUpdate) SetType(v ClickupIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


