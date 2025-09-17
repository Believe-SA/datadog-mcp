# IssueRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignee** | Pointer to [**IssueAssigneeRelationship**](IssueAssigneeRelationship.md) |  | [optional] 
**Case** | Pointer to [**IssueCaseRelationship**](IssueCaseRelationship.md) |  | [optional] 
**TeamOwners** | Pointer to [**IssueTeamOwnersRelationship**](IssueTeamOwnersRelationship.md) |  | [optional] 

## Methods

### NewIssueRelationships

`func NewIssueRelationships() *IssueRelationships`

NewIssueRelationships instantiates a new IssueRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueRelationshipsWithDefaults

`func NewIssueRelationshipsWithDefaults() *IssueRelationships`

NewIssueRelationshipsWithDefaults instantiates a new IssueRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignee

`func (o *IssueRelationships) GetAssignee() IssueAssigneeRelationship`

GetAssignee returns the Assignee field if non-nil, zero value otherwise.

### GetAssigneeOk

`func (o *IssueRelationships) GetAssigneeOk() (*IssueAssigneeRelationship, bool)`

GetAssigneeOk returns a tuple with the Assignee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignee

`func (o *IssueRelationships) SetAssignee(v IssueAssigneeRelationship)`

SetAssignee sets Assignee field to given value.

### HasAssignee

`func (o *IssueRelationships) HasAssignee() bool`

HasAssignee returns a boolean if a field has been set.

### GetCase

`func (o *IssueRelationships) GetCase() IssueCaseRelationship`

GetCase returns the Case field if non-nil, zero value otherwise.

### GetCaseOk

`func (o *IssueRelationships) GetCaseOk() (*IssueCaseRelationship, bool)`

GetCaseOk returns a tuple with the Case field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCase

`func (o *IssueRelationships) SetCase(v IssueCaseRelationship)`

SetCase sets Case field to given value.

### HasCase

`func (o *IssueRelationships) HasCase() bool`

HasCase returns a boolean if a field has been set.

### GetTeamOwners

`func (o *IssueRelationships) GetTeamOwners() IssueTeamOwnersRelationship`

GetTeamOwners returns the TeamOwners field if non-nil, zero value otherwise.

### GetTeamOwnersOk

`func (o *IssueRelationships) GetTeamOwnersOk() (*IssueTeamOwnersRelationship, bool)`

GetTeamOwnersOk returns a tuple with the TeamOwners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeamOwners

`func (o *IssueRelationships) SetTeamOwners(v IssueTeamOwnersRelationship)`

SetTeamOwners sets TeamOwners field to given value.

### HasTeamOwners

`func (o *IssueRelationships) HasTeamOwners() bool`

HasTeamOwners returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


