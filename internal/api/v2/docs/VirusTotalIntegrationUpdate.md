# VirusTotalIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**VirusTotalAPIKeyUpdate**](VirusTotalAPIKeyUpdate.md) |  | [optional] 
**Type** | [**VirusTotalIntegrationType**](VirusTotalIntegrationType.md) |  | 

## Methods

### NewVirusTotalIntegrationUpdate

`func NewVirusTotalIntegrationUpdate(type_ VirusTotalIntegrationType, ) *VirusTotalIntegrationUpdate`

NewVirusTotalIntegrationUpdate instantiates a new VirusTotalIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVirusTotalIntegrationUpdateWithDefaults

`func NewVirusTotalIntegrationUpdateWithDefaults() *VirusTotalIntegrationUpdate`

NewVirusTotalIntegrationUpdateWithDefaults instantiates a new VirusTotalIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *VirusTotalIntegrationUpdate) GetCredentials() VirusTotalAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *VirusTotalIntegrationUpdate) GetCredentialsOk() (*VirusTotalAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *VirusTotalIntegrationUpdate) SetCredentials(v VirusTotalAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *VirusTotalIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *VirusTotalIntegrationUpdate) GetType() VirusTotalIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *VirusTotalIntegrationUpdate) GetTypeOk() (*VirusTotalIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *VirusTotalIntegrationUpdate) SetType(v VirusTotalIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


