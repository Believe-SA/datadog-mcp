# ServiceNowIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**ServiceNowBasicAuth**](ServiceNowBasicAuth.md) |  | 
**Type** | [**ServiceNowIntegrationType**](ServiceNowIntegrationType.md) |  | 

## Methods

### NewServiceNowIntegration

`func NewServiceNowIntegration(credentials ServiceNowBasicAuth, type_ ServiceNowIntegrationType, ) *ServiceNowIntegration`

NewServiceNowIntegration instantiates a new ServiceNowIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceNowIntegrationWithDefaults

`func NewServiceNowIntegrationWithDefaults() *ServiceNowIntegration`

NewServiceNowIntegrationWithDefaults instantiates a new ServiceNowIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ServiceNowIntegration) GetCredentials() ServiceNowBasicAuth`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ServiceNowIntegration) GetCredentialsOk() (*ServiceNowBasicAuth, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ServiceNowIntegration) SetCredentials(v ServiceNowBasicAuth)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *ServiceNowIntegration) GetType() ServiceNowIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceNowIntegration) GetTypeOk() (*ServiceNowIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceNowIntegration) SetType(v ServiceNowIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


