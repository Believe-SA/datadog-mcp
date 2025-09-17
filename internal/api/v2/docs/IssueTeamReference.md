# IssueTeamReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Team identifier. | 
**Type** | [**IssueTeamType**](IssueTeamType.md) |  | 

## Methods

### NewIssueTeamReference

`func NewIssueTeamReference(id string, type_ IssueTeamType, ) *IssueTeamReference`

NewIssueTeamReference instantiates a new IssueTeamReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueTeamReferenceWithDefaults

`func NewIssueTeamReferenceWithDefaults() *IssueTeamReference`

NewIssueTeamReferenceWithDefaults instantiates a new IssueTeamReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *IssueTeamReference) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IssueTeamReference) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IssueTeamReference) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IssueTeamReference) GetType() IssueTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueTeamReference) GetTypeOk() (*IssueTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueTeamReference) SetType(v IssueTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


