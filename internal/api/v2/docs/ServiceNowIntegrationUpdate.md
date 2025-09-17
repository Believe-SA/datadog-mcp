# ServiceNowIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**ServiceNowBasicAuthUpdate**](ServiceNowBasicAuthUpdate.md) |  | [optional] 
**Type** | [**ServiceNowIntegrationType**](ServiceNowIntegrationType.md) |  | 

## Methods

### NewServiceNowIntegrationUpdate

`func NewServiceNowIntegrationUpdate(type_ ServiceNowIntegrationType, ) *ServiceNowIntegrationUpdate`

NewServiceNowIntegrationUpdate instantiates a new ServiceNowIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceNowIntegrationUpdateWithDefaults

`func NewServiceNowIntegrationUpdateWithDefaults() *ServiceNowIntegrationUpdate`

NewServiceNowIntegrationUpdateWithDefaults instantiates a new ServiceNowIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ServiceNowIntegrationUpdate) GetCredentials() ServiceNowBasicAuthUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ServiceNowIntegrationUpdate) GetCredentialsOk() (*ServiceNowBasicAuthUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ServiceNowIntegrationUpdate) SetCredentials(v ServiceNowBasicAuthUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *ServiceNowIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *ServiceNowIntegrationUpdate) GetType() ServiceNowIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceNowIntegrationUpdate) GetTypeOk() (*ServiceNowIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceNowIntegrationUpdate) SetType(v ServiceNowIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


