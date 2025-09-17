# ClickupIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**ClickupAPIKey**](ClickupAPIKey.md) |  | 
**Type** | [**ClickupIntegrationType**](ClickupIntegrationType.md) |  | 

## Methods

### NewClickupIntegration

`func NewClickupIntegration(credentials ClickupAPIKey, type_ ClickupIntegrationType, ) *ClickupIntegration`

NewClickupIntegration instantiates a new ClickupIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClickupIntegrationWithDefaults

`func NewClickupIntegrationWithDefaults() *ClickupIntegration`

NewClickupIntegrationWithDefaults instantiates a new ClickupIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ClickupIntegration) GetCredentials() ClickupAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ClickupIntegration) GetCredentialsOk() (*ClickupAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ClickupIntegration) SetCredentials(v ClickupAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *ClickupIntegration) GetType() ClickupIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ClickupIntegration) GetTypeOk() (*ClickupIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ClickupIntegration) SetType(v ClickupIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


