# DatadogIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**DatadogAPIKey**](DatadogAPIKey.md) |  | 
**Type** | [**DatadogIntegrationType**](DatadogIntegrationType.md) |  | 

## Methods

### NewDatadogIntegration

`func NewDatadogIntegration(credentials DatadogAPIKey, type_ DatadogIntegrationType, ) *DatadogIntegration`

NewDatadogIntegration instantiates a new DatadogIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatadogIntegrationWithDefaults

`func NewDatadogIntegrationWithDefaults() *DatadogIntegration`

NewDatadogIntegrationWithDefaults instantiates a new DatadogIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *DatadogIntegration) GetCredentials() DatadogAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *DatadogIntegration) GetCredentialsOk() (*DatadogAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *DatadogIntegration) SetCredentials(v DatadogAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *DatadogIntegration) GetType() DatadogIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DatadogIntegration) GetTypeOk() (*DatadogIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DatadogIntegration) SetType(v DatadogIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


