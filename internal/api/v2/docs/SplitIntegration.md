# SplitIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**SplitAPIKey**](SplitAPIKey.md) |  | 
**Type** | [**SplitIntegrationType**](SplitIntegrationType.md) |  | 

## Methods

### NewSplitIntegration

`func NewSplitIntegration(credentials SplitAPIKey, type_ SplitIntegrationType, ) *SplitIntegration`

NewSplitIntegration instantiates a new SplitIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplitIntegrationWithDefaults

`func NewSplitIntegrationWithDefaults() *SplitIntegration`

NewSplitIntegrationWithDefaults instantiates a new SplitIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *SplitIntegration) GetCredentials() SplitAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *SplitIntegration) GetCredentialsOk() (*SplitAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *SplitIntegration) SetCredentials(v SplitAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *SplitIntegration) GetType() SplitIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SplitIntegration) GetTypeOk() (*SplitIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SplitIntegration) SetType(v SplitIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


