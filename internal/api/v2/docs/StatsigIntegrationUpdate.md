# StatsigIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**StatsigAPIKeyUpdate**](StatsigAPIKeyUpdate.md) |  | [optional] 
**Type** | [**StatsigIntegrationType**](StatsigIntegrationType.md) |  | 

## Methods

### NewStatsigIntegrationUpdate

`func NewStatsigIntegrationUpdate(type_ StatsigIntegrationType, ) *StatsigIntegrationUpdate`

NewStatsigIntegrationUpdate instantiates a new StatsigIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStatsigIntegrationUpdateWithDefaults

`func NewStatsigIntegrationUpdateWithDefaults() *StatsigIntegrationUpdate`

NewStatsigIntegrationUpdateWithDefaults instantiates a new StatsigIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *StatsigIntegrationUpdate) GetCredentials() StatsigAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *StatsigIntegrationUpdate) GetCredentialsOk() (*StatsigAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *StatsigIntegrationUpdate) SetCredentials(v StatsigAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *StatsigIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *StatsigIntegrationUpdate) GetType() StatsigIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StatsigIntegrationUpdate) GetTypeOk() (*StatsigIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StatsigIntegrationUpdate) SetType(v StatsigIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


