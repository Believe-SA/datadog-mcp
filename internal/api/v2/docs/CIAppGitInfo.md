# CIAppGitInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorEmail** | **string** | The commit author email. | 
**AuthorName** | Pointer to **NullableString** | The commit author name. | [optional] 
**AuthorTime** | Pointer to **NullableString** | The commit author timestamp in RFC3339 format. | [optional] 
**Branch** | Pointer to **NullableString** | The branch name (if a tag use the tag parameter). | [optional] 
**CommitTime** | Pointer to **NullableString** | The commit timestamp in RFC3339 format. | [optional] 
**CommitterEmail** | Pointer to **NullableString** | The committer email. | [optional] 
**CommitterName** | Pointer to **NullableString** | The committer name. | [optional] 
**DefaultBranch** | Pointer to **NullableString** | The Git repository&#39;s default branch. | [optional] 
**Message** | Pointer to **NullableString** | The commit message. | [optional] 
**RepositoryUrl** | **string** | The URL of the repository. | 
**Sha** | **string** | The git commit SHA. | 
**Tag** | Pointer to **NullableString** | The tag name (if a branch use the branch parameter). | [optional] 

## Methods

### NewCIAppGitInfo

`func NewCIAppGitInfo(authorEmail string, repositoryUrl string, sha string, ) *CIAppGitInfo`

NewCIAppGitInfo instantiates a new CIAppGitInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppGitInfoWithDefaults

`func NewCIAppGitInfoWithDefaults() *CIAppGitInfo`

NewCIAppGitInfoWithDefaults instantiates a new CIAppGitInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorEmail

`func (o *CIAppGitInfo) GetAuthorEmail() string`

GetAuthorEmail returns the AuthorEmail field if non-nil, zero value otherwise.

### GetAuthorEmailOk

`func (o *CIAppGitInfo) GetAuthorEmailOk() (*string, bool)`

GetAuthorEmailOk returns a tuple with the AuthorEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorEmail

`func (o *CIAppGitInfo) SetAuthorEmail(v string)`

SetAuthorEmail sets AuthorEmail field to given value.


### GetAuthorName

`func (o *CIAppGitInfo) GetAuthorName() string`

GetAuthorName returns the AuthorName field if non-nil, zero value otherwise.

### GetAuthorNameOk

`func (o *CIAppGitInfo) GetAuthorNameOk() (*string, bool)`

GetAuthorNameOk returns a tuple with the AuthorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorName

`func (o *CIAppGitInfo) SetAuthorName(v string)`

SetAuthorName sets AuthorName field to given value.

### HasAuthorName

`func (o *CIAppGitInfo) HasAuthorName() bool`

HasAuthorName returns a boolean if a field has been set.

### SetAuthorNameNil

`func (o *CIAppGitInfo) SetAuthorNameNil(b bool)`

 SetAuthorNameNil sets the value for AuthorName to be an explicit nil

### UnsetAuthorName
`func (o *CIAppGitInfo) UnsetAuthorName()`

UnsetAuthorName ensures that no value is present for AuthorName, not even an explicit nil
### GetAuthorTime

`func (o *CIAppGitInfo) GetAuthorTime() string`

GetAuthorTime returns the AuthorTime field if non-nil, zero value otherwise.

### GetAuthorTimeOk

`func (o *CIAppGitInfo) GetAuthorTimeOk() (*string, bool)`

GetAuthorTimeOk returns a tuple with the AuthorTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorTime

`func (o *CIAppGitInfo) SetAuthorTime(v string)`

SetAuthorTime sets AuthorTime field to given value.

### HasAuthorTime

`func (o *CIAppGitInfo) HasAuthorTime() bool`

HasAuthorTime returns a boolean if a field has been set.

### SetAuthorTimeNil

`func (o *CIAppGitInfo) SetAuthorTimeNil(b bool)`

 SetAuthorTimeNil sets the value for AuthorTime to be an explicit nil

### UnsetAuthorTime
`func (o *CIAppGitInfo) UnsetAuthorTime()`

UnsetAuthorTime ensures that no value is present for AuthorTime, not even an explicit nil
### GetBranch

`func (o *CIAppGitInfo) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *CIAppGitInfo) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *CIAppGitInfo) SetBranch(v string)`

SetBranch sets Branch field to given value.

### HasBranch

`func (o *CIAppGitInfo) HasBranch() bool`

HasBranch returns a boolean if a field has been set.

### SetBranchNil

`func (o *CIAppGitInfo) SetBranchNil(b bool)`

 SetBranchNil sets the value for Branch to be an explicit nil

### UnsetBranch
`func (o *CIAppGitInfo) UnsetBranch()`

UnsetBranch ensures that no value is present for Branch, not even an explicit nil
### GetCommitTime

`func (o *CIAppGitInfo) GetCommitTime() string`

GetCommitTime returns the CommitTime field if non-nil, zero value otherwise.

### GetCommitTimeOk

`func (o *CIAppGitInfo) GetCommitTimeOk() (*string, bool)`

GetCommitTimeOk returns a tuple with the CommitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitTime

`func (o *CIAppGitInfo) SetCommitTime(v string)`

SetCommitTime sets CommitTime field to given value.

### HasCommitTime

`func (o *CIAppGitInfo) HasCommitTime() bool`

HasCommitTime returns a boolean if a field has been set.

### SetCommitTimeNil

`func (o *CIAppGitInfo) SetCommitTimeNil(b bool)`

 SetCommitTimeNil sets the value for CommitTime to be an explicit nil

### UnsetCommitTime
`func (o *CIAppGitInfo) UnsetCommitTime()`

UnsetCommitTime ensures that no value is present for CommitTime, not even an explicit nil
### GetCommitterEmail

`func (o *CIAppGitInfo) GetCommitterEmail() string`

GetCommitterEmail returns the CommitterEmail field if non-nil, zero value otherwise.

### GetCommitterEmailOk

`func (o *CIAppGitInfo) GetCommitterEmailOk() (*string, bool)`

GetCommitterEmailOk returns a tuple with the CommitterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitterEmail

`func (o *CIAppGitInfo) SetCommitterEmail(v string)`

SetCommitterEmail sets CommitterEmail field to given value.

### HasCommitterEmail

`func (o *CIAppGitInfo) HasCommitterEmail() bool`

HasCommitterEmail returns a boolean if a field has been set.

### SetCommitterEmailNil

`func (o *CIAppGitInfo) SetCommitterEmailNil(b bool)`

 SetCommitterEmailNil sets the value for CommitterEmail to be an explicit nil

### UnsetCommitterEmail
`func (o *CIAppGitInfo) UnsetCommitterEmail()`

UnsetCommitterEmail ensures that no value is present for CommitterEmail, not even an explicit nil
### GetCommitterName

`func (o *CIAppGitInfo) GetCommitterName() string`

GetCommitterName returns the CommitterName field if non-nil, zero value otherwise.

### GetCommitterNameOk

`func (o *CIAppGitInfo) GetCommitterNameOk() (*string, bool)`

GetCommitterNameOk returns a tuple with the CommitterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitterName

`func (o *CIAppGitInfo) SetCommitterName(v string)`

SetCommitterName sets CommitterName field to given value.

### HasCommitterName

`func (o *CIAppGitInfo) HasCommitterName() bool`

HasCommitterName returns a boolean if a field has been set.

### SetCommitterNameNil

`func (o *CIAppGitInfo) SetCommitterNameNil(b bool)`

 SetCommitterNameNil sets the value for CommitterName to be an explicit nil

### UnsetCommitterName
`func (o *CIAppGitInfo) UnsetCommitterName()`

UnsetCommitterName ensures that no value is present for CommitterName, not even an explicit nil
### GetDefaultBranch

`func (o *CIAppGitInfo) GetDefaultBranch() string`

GetDefaultBranch returns the DefaultBranch field if non-nil, zero value otherwise.

### GetDefaultBranchOk

`func (o *CIAppGitInfo) GetDefaultBranchOk() (*string, bool)`

GetDefaultBranchOk returns a tuple with the DefaultBranch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultBranch

`func (o *CIAppGitInfo) SetDefaultBranch(v string)`

SetDefaultBranch sets DefaultBranch field to given value.

### HasDefaultBranch

`func (o *CIAppGitInfo) HasDefaultBranch() bool`

HasDefaultBranch returns a boolean if a field has been set.

### SetDefaultBranchNil

`func (o *CIAppGitInfo) SetDefaultBranchNil(b bool)`

 SetDefaultBranchNil sets the value for DefaultBranch to be an explicit nil

### UnsetDefaultBranch
`func (o *CIAppGitInfo) UnsetDefaultBranch()`

UnsetDefaultBranch ensures that no value is present for DefaultBranch, not even an explicit nil
### GetMessage

`func (o *CIAppGitInfo) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CIAppGitInfo) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CIAppGitInfo) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *CIAppGitInfo) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### SetMessageNil

`func (o *CIAppGitInfo) SetMessageNil(b bool)`

 SetMessageNil sets the value for Message to be an explicit nil

### UnsetMessage
`func (o *CIAppGitInfo) UnsetMessage()`

UnsetMessage ensures that no value is present for Message, not even an explicit nil
### GetRepositoryUrl

`func (o *CIAppGitInfo) GetRepositoryUrl() string`

GetRepositoryUrl returns the RepositoryUrl field if non-nil, zero value otherwise.

### GetRepositoryUrlOk

`func (o *CIAppGitInfo) GetRepositoryUrlOk() (*string, bool)`

GetRepositoryUrlOk returns a tuple with the RepositoryUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepositoryUrl

`func (o *CIAppGitInfo) SetRepositoryUrl(v string)`

SetRepositoryUrl sets RepositoryUrl field to given value.


### GetSha

`func (o *CIAppGitInfo) GetSha() string`

GetSha returns the Sha field if non-nil, zero value otherwise.

### GetShaOk

`func (o *CIAppGitInfo) GetShaOk() (*string, bool)`

GetShaOk returns a tuple with the Sha field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha

`func (o *CIAppGitInfo) SetSha(v string)`

SetSha sets Sha field to given value.


### GetTag

`func (o *CIAppGitInfo) GetTag() string`

GetTag returns the Tag field if non-nil, zero value otherwise.

### GetTagOk

`func (o *CIAppGitInfo) GetTagOk() (*string, bool)`

GetTagOk returns a tuple with the Tag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTag

`func (o *CIAppGitInfo) SetTag(v string)`

SetTag sets Tag field to given value.

### HasTag

`func (o *CIAppGitInfo) HasTag() bool`

HasTag returns a boolean if a field has been set.

### SetTagNil

`func (o *CIAppGitInfo) SetTagNil(b bool)`

 SetTagNil sets the value for Tag to be an explicit nil

### UnsetTag
`func (o *CIAppGitInfo) UnsetTag()`

UnsetTag ensures that no value is present for Tag, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


