# IssueTeamAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Handle** | Pointer to **string** | The team&#39;s identifier. | [optional] 
**Name** | Pointer to **string** | The name of the team. | [optional] 
**Summary** | Pointer to **string** | A brief summary of the team, derived from its description. | [optional] 

## Methods

### NewIssueTeamAttributes

`func NewIssueTeamAttributes() *IssueTeamAttributes`

NewIssueTeamAttributes instantiates a new IssueTeamAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueTeamAttributesWithDefaults

`func NewIssueTeamAttributesWithDefaults() *IssueTeamAttributes`

NewIssueTeamAttributesWithDefaults instantiates a new IssueTeamAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandle

`func (o *IssueTeamAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *IssueTeamAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *IssueTeamAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *IssueTeamAttributes) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetName

`func (o *IssueTeamAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IssueTeamAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IssueTeamAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *IssueTeamAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSummary

`func (o *IssueTeamAttributes) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *IssueTeamAttributes) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *IssueTeamAttributes) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *IssueTeamAttributes) HasSummary() bool`

HasSummary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


