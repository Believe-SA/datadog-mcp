# GCPIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**GCPServiceAccount**](GCPServiceAccount.md) |  | 
**Type** | [**GCPIntegrationType**](GCPIntegrationType.md) |  | 

## Methods

### NewGCPIntegration

`func NewGCPIntegration(credentials GCPServiceAccount, type_ GCPIntegrationType, ) *GCPIntegration`

NewGCPIntegration instantiates a new GCPIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPIntegrationWithDefaults

`func NewGCPIntegrationWithDefaults() *GCPIntegration`

NewGCPIntegrationWithDefaults instantiates a new GCPIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GCPIntegration) GetCredentials() GCPServiceAccount`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GCPIntegration) GetCredentialsOk() (*GCPServiceAccount, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GCPIntegration) SetCredentials(v GCPServiceAccount)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *GCPIntegration) GetType() GCPIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPIntegration) GetTypeOk() (*GCPIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPIntegration) SetType(v GCPIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


