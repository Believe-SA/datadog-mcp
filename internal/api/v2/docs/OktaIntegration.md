# OktaIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**OktaAPIToken**](OktaAPIToken.md) |  | 
**Type** | [**OktaIntegrationType**](OktaIntegrationType.md) |  | 

## Methods

### NewOktaIntegration

`func NewOktaIntegration(credentials OktaAPIToken, type_ OktaIntegrationType, ) *OktaIntegration`

NewOktaIntegration instantiates a new OktaIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaIntegrationWithDefaults

`func NewOktaIntegrationWithDefaults() *OktaIntegration`

NewOktaIntegrationWithDefaults instantiates a new OktaIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *OktaIntegration) GetCredentials() OktaAPIToken`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *OktaIntegration) GetCredentialsOk() (*OktaAPIToken, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *OktaIntegration) SetCredentials(v OktaAPIToken)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *OktaIntegration) GetType() OktaIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaIntegration) GetTypeOk() (*OktaIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaIntegration) SetType(v OktaIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


