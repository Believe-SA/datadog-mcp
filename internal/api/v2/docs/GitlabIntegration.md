# GitlabIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | [**GitlabAPIKey**](GitlabAPIKey.md) |  | 
**Type** | [**GitlabIntegrationType**](GitlabIntegrationType.md) |  | 

## Methods

### NewGitlabIntegration

`func NewGitlabIntegration(credentials GitlabAPIKey, type_ GitlabIntegrationType, ) *GitlabIntegration`

NewGitlabIntegration instantiates a new GitlabIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGitlabIntegrationWithDefaults

`func NewGitlabIntegrationWithDefaults() *GitlabIntegration`

NewGitlabIntegrationWithDefaults instantiates a new GitlabIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *GitlabIntegration) GetCredentials() GitlabAPIKey`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *GitlabIntegration) GetCredentialsOk() (*GitlabAPIKey, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *GitlabIntegration) SetCredentials(v GitlabAPIKey)`

SetCredentials sets Credentials field to given value.


### GetType

`func (o *GitlabIntegration) GetType() GitlabIntegrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GitlabIntegration) GetTypeOk() (*GitlabIntegrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GitlabIntegration) SetType(v GitlabIntegrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


