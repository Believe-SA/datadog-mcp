# GCPIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**GCPServiceAccountUpdate**](GCPServiceAccountUpdate.md) |  | [optional] 
**Type** | [**GCPIntegrationType**](GCPIntegrationType.md) |  | 

## Methods

### NewGCPIntegrationUpdate

`func NewGCPIntegrationUpdate(type_ GCPIntegrationType, ) *GCPIntegrationUpdate`

NewGCPIntegrationUpdate instantiates a new GCPIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPIntegrationUpdateWithDefaults

`func NewGCPIntegrationUpdateWithDefaults() *GCPIntegrationUpdate`

NewGCPIntegrationUpdateWithDefaults instantiates a new GCPIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GCPIntegrationUpdate) GetCredentials() GCPServiceAccountUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GCPIntegrationUpdate) GetCredentialsOk() (*GCPServiceAccountUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GCPIntegrationUpdate) SetCredentials(v GCPServiceAccountUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *GCPIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *GCPIntegrationUpdate) GetType() GCPIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPIntegrationUpdate) GetTypeOk() (*GCPIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPIntegrationUpdate) SetType(v GCPIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


