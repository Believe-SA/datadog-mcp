# AsanaIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**AsanaAccessTokenUpdate**](AsanaAccessTokenUpdate.md) |  | [optional] 
**Type** | [**AsanaIntegrationType**](AsanaIntegrationType.md) |  | 

## Methods

### NewAsanaIntegrationUpdate

`func NewAsanaIntegrationUpdate(type_ AsanaIntegrationType, ) *AsanaIntegrationUpdate`

NewAsanaIntegrationUpdate instantiates a new AsanaIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAsanaIntegrationUpdateWithDefaults

`func NewAsanaIntegrationUpdateWithDefaults() *AsanaIntegrationUpdate`

NewAsanaIntegrationUpdateWithDefaults instantiates a new AsanaIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *AsanaIntegrationUpdate) GetCredentials() AsanaAccessTokenUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *AsanaIntegrationUpdate) GetCredentialsOk() (*AsanaAccessTokenUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *AsanaIntegrationUpdate) SetCredentials(v AsanaAccessTokenUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *AsanaIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *AsanaIntegrationUpdate) GetType() AsanaIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AsanaIntegrationUpdate) GetTypeOk() (*AsanaIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AsanaIntegrationUpdate) SetType(v AsanaIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


