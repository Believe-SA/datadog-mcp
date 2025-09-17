# GitlabAPIKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiToken** | **string** | The &#x60;GitlabAPIKey&#x60; &#x60;api_token&#x60;. | 
**Type** | [**GitlabAPIKeyType**](GitlabAPIKeyType.md) |  | 

## Methods

### NewGitlabAPIKey

`func NewGitlabAPIKey(apiToken string, type_ GitlabAPIKeyType, ) *GitlabAPIKey`

NewGitlabAPIKey instantiates a new GitlabAPIKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGitlabAPIKeyWithDefaults

`func NewGitlabAPIKeyWithDefaults() *GitlabAPIKey`

NewGitlabAPIKeyWithDefaults instantiates a new GitlabAPIKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiToken

`func (o *GitlabAPIKey) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *GitlabAPIKey) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *GitlabAPIKey) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.


### GetType

`func (o *GitlabAPIKey) GetType() GitlabAPIKeyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GitlabAPIKey) GetTypeOk() (*GitlabAPIKeyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GitlabAPIKey) SetType(v GitlabAPIKeyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


