# AzureIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**AzureTenantUpdate**](AzureTenantUpdate.md) |  | [optional] 
**Type** | [**AzureIntegrationType**](AzureIntegrationType.md) |  | 

## Methods

### NewAzureIntegrationUpdate

`func NewAzureIntegrationUpdate(type_ AzureIntegrationType, ) *AzureIntegrationUpdate`

NewAzureIntegrationUpdate instantiates a new AzureIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureIntegrationUpdateWithDefaults

`func NewAzureIntegrationUpdateWithDefaults() *AzureIntegrationUpdate`

NewAzureIntegrationUpdateWithDefaults instantiates a new AzureIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AzureIntegrationUpdate) GetCredentials() AzureTenantUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AzureIntegrationUpdate) GetCredentialsOk() (*AzureTenantUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AzureIntegrationUpdate) SetCredentials(v AzureTenantUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *AzureIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *AzureIntegrationUpdate) GetType() AzureIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureIntegrationUpdate) GetTypeOk() (*AzureIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureIntegrationUpdate) SetType(v AzureIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


