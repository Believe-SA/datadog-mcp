# FreshserviceIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**FreshserviceAPIKeyUpdate**](FreshserviceAPIKeyUpdate.md) |  | [optional] 
**Type** | [**FreshserviceIntegrationType**](FreshserviceIntegrationType.md) |  | 

## Methods

### NewFreshserviceIntegrationUpdate

`func NewFreshserviceIntegrationUpdate(type_ FreshserviceIntegrationType, ) *FreshserviceIntegrationUpdate`

NewFreshserviceIntegrationUpdate instantiates a new FreshserviceIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFreshserviceIntegrationUpdateWithDefaults

`func NewFreshserviceIntegrationUpdateWithDefaults() *FreshserviceIntegrationUpdate`

NewFreshserviceIntegrationUpdateWithDefaults instantiates a new FreshserviceIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *FreshserviceIntegrationUpdate) GetCredentials() FreshserviceAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *FreshserviceIntegrationUpdate) GetCredentialsOk() (*FreshserviceAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *FreshserviceIntegrationUpdate) SetCredentials(v FreshserviceAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *FreshserviceIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *FreshserviceIntegrationUpdate) GetType() FreshserviceIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FreshserviceIntegrationUpdate) GetTypeOk() (*FreshserviceIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FreshserviceIntegrationUpdate) SetType(v FreshserviceIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


