# FastlyIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**FastlyAPIKeyUpdate**](FastlyAPIKeyUpdate.md) |  | [optional] 
**Type** | [**FastlyIntegrationType**](FastlyIntegrationType.md) |  | 

## Methods

### NewFastlyIntegrationUpdate

`func NewFastlyIntegrationUpdate(type_ FastlyIntegrationType, ) *FastlyIntegrationUpdate`

NewFastlyIntegrationUpdate instantiates a new FastlyIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyIntegrationUpdateWithDefaults

`func NewFastlyIntegrationUpdateWithDefaults() *FastlyIntegrationUpdate`

NewFastlyIntegrationUpdateWithDefaults instantiates a new FastlyIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *FastlyIntegrationUpdate) GetCredentials() FastlyAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *FastlyIntegrationUpdate) GetCredentialsOk() (*FastlyAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *FastlyIntegrationUpdate) SetCredentials(v FastlyAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *FastlyIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *FastlyIntegrationUpdate) GetType() FastlyIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FastlyIntegrationUpdate) GetTypeOk() (*FastlyIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FastlyIntegrationUpdate) SetType(v FastlyIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


