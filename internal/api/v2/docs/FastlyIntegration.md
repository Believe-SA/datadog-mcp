# FastlyIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**FastlyAPIKey**](FastlyAPIKey.md) |  | 
**Type** | [**FastlyIntegrationType**](FastlyIntegrationType.md) |  | 

## Methods

### NewFastlyIntegration

`func NewFastlyIntegration(credentials FastlyAPIKey, type_ FastlyIntegrationType, ) *FastlyIntegration`

NewFastlyIntegration instantiates a new FastlyIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyIntegrationWithDefaults

`func NewFastlyIntegrationWithDefaults() *FastlyIntegration`

NewFastlyIntegrationWithDefaults instantiates a new FastlyIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *FastlyIntegration) GetCredentials() FastlyAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *FastlyIntegration) GetCredentialsOk() (*FastlyAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *FastlyIntegration) SetCredentials(v FastlyAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *FastlyIntegration) GetType() FastlyIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FastlyIntegration) GetTypeOk() (*FastlyIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FastlyIntegration) SetType(v FastlyIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


