# AzureIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**AzureTenant**](AzureTenant.md) |  | 
**Type** | [**AzureIntegrationType**](AzureIntegrationType.md) |  | 

## Methods

### NewAzureIntegration

`func NewAzureIntegration(credentials AzureTenant, type_ AzureIntegrationType, ) *AzureIntegration`

NewAzureIntegration instantiates a new AzureIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureIntegrationWithDefaults

`func NewAzureIntegrationWithDefaults() *AzureIntegration`

NewAzureIntegrationWithDefaults instantiates a new AzureIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AzureIntegration) GetCredentials() AzureTenant`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AzureIntegration) GetCredentialsOk() (*AzureTenant, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AzureIntegration) SetCredentials(v AzureTenant)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *AzureIntegration) GetType() AzureIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AzureIntegration) GetTypeOk() (*AzureIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AzureIntegration) SetType(v AzureIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


