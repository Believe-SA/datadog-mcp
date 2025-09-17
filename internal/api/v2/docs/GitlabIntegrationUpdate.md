# GitlabIntegrationUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**GitlabAPIKeyUpdate**](GitlabAPIKeyUpdate.md) |  | [optional] 
**Type** | [**GitlabIntegrationType**](GitlabIntegrationType.md) |  | 

## Methods

### NewGitlabIntegrationUpdate

`func NewGitlabIntegrationUpdate(type_ GitlabIntegrationType, ) *GitlabIntegrationUpdate`

NewGitlabIntegrationUpdate instantiates a new GitlabIntegrationUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGitlabIntegrationUpdateWithDefaults

`func NewGitlabIntegrationUpdateWithDefaults() *GitlabIntegrationUpdate`

NewGitlabIntegrationUpdateWithDefaults instantiates a new GitlabIntegrationUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GitlabIntegrationUpdate) GetCredentials() GitlabAPIKeyUpdate`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GitlabIntegrationUpdate) GetCredentialsOk() (*GitlabAPIKeyUpdate, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GitlabIntegrationUpdate) SetCredentials(v GitlabAPIKeyUpdate)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *GitlabIntegrationUpdate) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.

### GetType

`func (o *GitlabIntegrationUpdate) GetType() GitlabIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GitlabIntegrationUpdate) GetTypeOk() (*GitlabIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GitlabIntegrationUpdate) SetType(v GitlabIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


