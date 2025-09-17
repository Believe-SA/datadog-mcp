# ActionConnectionIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**VirusTotalAPIKey**](VirusTotalAPIKey.md) |  | 
**Type** | [**VirusTotalIntegrationType**](VirusTotalIntegrationType.md) |  | 
**BaseUrl** | **string** | Base HTTP url for the integration | 

## Methods

### NewActionConnectionIntegration

`func NewActionConnectionIntegration(credentials VirusTotalAPIKey, type_ VirusTotalIntegrationType, baseUrl string, ) *ActionConnectionIntegration`

NewActionConnectionIntegration instantiates a new ActionConnectionIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionConnectionIntegrationWithDefaults

`func NewActionConnectionIntegrationWithDefaults() *ActionConnectionIntegration`

NewActionConnectionIntegrationWithDefaults instantiates a new ActionConnectionIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *ActionConnectionIntegration) GetCredentials() VirusTotalAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *ActionConnectionIntegration) GetCredentialsOk() (*VirusTotalAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *ActionConnectionIntegration) SetCredentials(v VirusTotalAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *ActionConnectionIntegration) GetType() VirusTotalIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActionConnectionIntegration) GetTypeOk() (*VirusTotalIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActionConnectionIntegration) SetType(v VirusTotalIntegrationType)`

SetType sets Type field to given value.


### GetBaseUrl

`func (o *ActionConnectionIntegration) GetBaseUrl() string`

GetBaseUrl returns the BaseUrl field if non-nil, zero value otherwise.

### GetBaseUrlOk

`func (o *ActionConnectionIntegration) GetBaseUrlOk() (*string, bool)`

GetBaseUrlOk returns a tuple with the BaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseUrl

`func (o *ActionConnectionIntegration) SetBaseUrl(v string)`

SetBaseUrl sets BaseUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


