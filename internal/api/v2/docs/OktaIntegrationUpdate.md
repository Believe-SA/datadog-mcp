# OktaIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**OktaAPITokenUpdate**](OktaAPITokenUpdate.md) |  | [optional] 
**Type** | [**OktaIntegrationType**](OktaIntegrationType.md) |  | 

## Methods

### NewOktaIntegrationUpdate

`func NewOktaIntegrationUpdate(type_ OktaIntegrationType, ) *OktaIntegrationUpdate`

NewOktaIntegrationUpdate instantiates a new OktaIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaIntegrationUpdateWithDefaults

`func NewOktaIntegrationUpdateWithDefaults() *OktaIntegrationUpdate`

NewOktaIntegrationUpdateWithDefaults instantiates a new OktaIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *OktaIntegrationUpdate) GetCredentials() OktaAPITokenUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *OktaIntegrationUpdate) GetCredentialsOk() (*OktaAPITokenUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *OktaIntegrationUpdate) SetCredentials(v OktaAPITokenUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *OktaIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *OktaIntegrationUpdate) GetType() OktaIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaIntegrationUpdate) GetTypeOk() (*OktaIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaIntegrationUpdate) SetType(v OktaIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


