# IssueTeamOwnersRelationship

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IssueTeamReference**](IssueTeamReference.md) | Array of teams that are owners of the issue. | 

## Methods

### NewIssueTeamOwnersRelationship

`func NewIssueTeamOwnersRelationship(data []IssueTeamReference, ) *IssueTeamOwnersRelationship`

NewIssueTeamOwnersRelationship instantiates a new IssueTeamOwnersRelationship object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueTeamOwnersRelationshipWithDefaults

`func NewIssueTeamOwnersRelationshipWithDefaults() *IssueTeamOwnersRelationship`

NewIssueTeamOwnersRelationshipWithDefaults instantiates a new IssueTeamOwnersRelationship object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IssueTeamOwnersRelationship) GetData() []IssueTeamReference`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IssueTeamOwnersRelationship) GetDataOk() (*[]IssueTeamReference, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IssueTeamOwnersRelationship) SetData(v []IssueTeamReference)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


