# StatsigIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**StatsigAPIKey**](StatsigAPIKey.md) |  | 
**Type** | [**StatsigIntegrationType**](StatsigIntegrationType.md) |  | 

## Methods

### NewStatsigIntegration

`func NewStatsigIntegration(credentials StatsigAPIKey, type_ StatsigIntegrationType, ) *StatsigIntegration`

NewStatsigIntegration instantiates a new StatsigIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatsigIntegrationWithDefaults

`func NewStatsigIntegrationWithDefaults() *StatsigIntegration`

NewStatsigIntegrationWithDefaults instantiates a new StatsigIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *StatsigIntegration) GetCredentials() StatsigAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *StatsigIntegration) GetCredentialsOk() (*StatsigAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *StatsigIntegration) SetCredentials(v StatsigAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *StatsigIntegration) GetType() StatsigIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StatsigIntegration) GetTypeOk() (*StatsigIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StatsigIntegration) SetType(v StatsigIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


