# AsanaIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**AsanaAccessToken**](AsanaAccessToken.md) |  | 
**Type** | [**AsanaIntegrationType**](AsanaIntegrationType.md) |  | 

## Methods

### NewAsanaIntegration

`func NewAsanaIntegration(credentials AsanaAccessToken, type_ AsanaIntegrationType, ) *AsanaIntegration`

NewAsanaIntegration instantiates a new AsanaIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAsanaIntegrationWithDefaults

`func NewAsanaIntegrationWithDefaults() *AsanaIntegration`

NewAsanaIntegrationWithDefaults instantiates a new AsanaIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AsanaIntegration) GetCredentials() AsanaAccessToken`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AsanaIntegration) GetCredentialsOk() (*AsanaAccessToken, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AsanaIntegration) SetCredentials(v AsanaAccessToken)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *AsanaIntegration) GetType() AsanaIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AsanaIntegration) GetTypeOk() (*AsanaIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AsanaIntegration) SetType(v AsanaIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


