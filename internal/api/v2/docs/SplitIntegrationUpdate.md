# SplitIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**SplitAPIKeyUpdate**](SplitAPIKeyUpdate.md) |  | [optional] 
**Type** | [**SplitIntegrationType**](SplitIntegrationType.md) |  | 

## Methods

### NewSplitIntegrationUpdate

`func NewSplitIntegrationUpdate(type_ SplitIntegrationType, ) *SplitIntegrationUpdate`

NewSplitIntegrationUpdate instantiates a new SplitIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplitIntegrationUpdateWithDefaults

`func NewSplitIntegrationUpdateWithDefaults() *SplitIntegrationUpdate`

NewSplitIntegrationUpdateWithDefaults instantiates a new SplitIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *SplitIntegrationUpdate) GetCredentials() SplitAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *SplitIntegrationUpdate) GetCredentialsOk() (*SplitAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *SplitIntegrationUpdate) SetCredentials(v SplitAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *SplitIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *SplitIntegrationUpdate) GetType() SplitIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SplitIntegrationUpdate) GetTypeOk() (*SplitIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SplitIntegrationUpdate) SetType(v SplitIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


