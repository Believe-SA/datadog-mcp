# ActionConnectionIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**VirusTotalAPIKeyUpdate**](VirusTotalAPIKeyUpdate.md) |  | [optional] 
**Type** | [**VirusTotalIntegrationType**](VirusTotalIntegrationType.md) |  | 
**BaseUrl** | Pointer to **string** | Base HTTP url for the integration | [optional] 

## Methods

### NewActionConnectionIntegrationUpdate

`func NewActionConnectionIntegrationUpdate(type_ VirusTotalIntegrationType, ) *ActionConnectionIntegrationUpdate`

NewActionConnectionIntegrationUpdate instantiates a new ActionConnectionIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionConnectionIntegrationUpdateWithDefaults

`func NewActionConnectionIntegrationUpdateWithDefaults() *ActionConnectionIntegrationUpdate`

NewActionConnectionIntegrationUpdateWithDefaults instantiates a new ActionConnectionIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ActionConnectionIntegrationUpdate) GetCredentials() VirusTotalAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ActionConnectionIntegrationUpdate) GetCredentialsOk() (*VirusTotalAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ActionConnectionIntegrationUpdate) SetCredentials(v VirusTotalAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *ActionConnectionIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *ActionConnectionIntegrationUpdate) GetType() VirusTotalIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActionConnectionIntegrationUpdate) GetTypeOk() (*VirusTotalIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActionConnectionIntegrationUpdate) SetType(v VirusTotalIntegrationType)`

SetType sets Type field to given value.


### GetBaseUrl

`func (o *ActionConnectionIntegrationUpdate) GetBaseUrl() string`

GetBaseUrl returns the BaseUrl field if non-nil, zero value otherwise.

### GetBaseUrlOk

`func (o *ActionConnectionIntegrationUpdate) GetBaseUrlOk() (*string, bool)`

GetBaseUrlOk returns a tuple with the BaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseUrl

`func (o *ActionConnectionIntegrationUpdate) SetBaseUrl(v string)`

SetBaseUrl sets BaseUrl field to given value.

### HasBaseUrl

`func (o *ActionConnectionIntegrationUpdate) HasBaseUrl() bool`

HasBaseUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


