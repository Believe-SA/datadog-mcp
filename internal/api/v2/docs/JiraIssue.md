# JiraIssue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Result** | Pointer to [**JiraIssueResult**](JiraIssueResult.md) |  | [optional] 
**Status** | Pointer to [**Case3rdPartyTicketStatus**](Case3rdPartyTicketStatus.md) |  | [optional] [default to IN_PROGRESS]

## Methods

### NewJiraIssue

`func NewJiraIssue() *JiraIssue`

NewJiraIssue instantiates a new JiraIssue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJiraIssueWithDefaults

`func NewJiraIssueWithDefaults() *JiraIssue`

NewJiraIssueWithDefaults instantiates a new JiraIssue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResult

`func (o *JiraIssue) GetResult() JiraIssueResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *JiraIssue) GetResultOk() (*JiraIssueResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *JiraIssue) SetResult(v JiraIssueResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *JiraIssue) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetStatus

`func (o *JiraIssue) GetStatus() Case3rdPartyTicketStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *JiraIssue) GetStatusOk() (*Case3rdPartyTicketStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *JiraIssue) SetStatus(v Case3rdPartyTicketStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *JiraIssue) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


