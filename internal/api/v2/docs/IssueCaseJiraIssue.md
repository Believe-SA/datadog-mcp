# IssueCaseJiraIssue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Result** | Pointer to [**IssueCaseJiraIssueResult**](IssueCaseJiraIssueResult.md) |  | [optional] 
**Status** | Pointer to **string** | Creation status of the Jira issue. | [optional] 

## Methods

### NewIssueCaseJiraIssue

`func NewIssueCaseJiraIssue() *IssueCaseJiraIssue`

NewIssueCaseJiraIssue instantiates a new IssueCaseJiraIssue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueCaseJiraIssueWithDefaults

`func NewIssueCaseJiraIssueWithDefaults() *IssueCaseJiraIssue`

NewIssueCaseJiraIssueWithDefaults instantiates a new IssueCaseJiraIssue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResult

`func (o *IssueCaseJiraIssue) GetResult() IssueCaseJiraIssueResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *IssueCaseJiraIssue) GetResultOk() (*IssueCaseJiraIssueResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *IssueCaseJiraIssue) SetResult(v IssueCaseJiraIssueResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *IssueCaseJiraIssue) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetStatus

`func (o *IssueCaseJiraIssue) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *IssueCaseJiraIssue) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *IssueCaseJiraIssue) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *IssueCaseJiraIssue) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


