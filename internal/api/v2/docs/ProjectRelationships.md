# ProjectRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MemberTeam** | Pointer to [**RelationshipToTeamLinks**](RelationshipToTeamLinks.md) |  | [optional] 
**MemberUser** | Pointer to [**UsersRelationship**](UsersRelationship.md) |  | [optional] 

## Methods

### NewProjectRelationships

`func NewProjectRelationships() *ProjectRelationships`

NewProjectRelationships instantiates a new ProjectRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectRelationshipsWithDefaults

`func NewProjectRelationshipsWithDefaults() *ProjectRelationships`

NewProjectRelationshipsWithDefaults instantiates a new ProjectRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMemberTeam

`func (o *ProjectRelationships) GetMemberTeam() RelationshipToTeamLinks`

GetMemberTeam returns the MemberTeam field if non-nil, zero value otherwise.

### GetMemberTeamOk

`func (o *ProjectRelationships) GetMemberTeamOk() (*RelationshipToTeamLinks, bool)`

GetMemberTeamOk returns a tuple with the MemberTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemberTeam

`func (o *ProjectRelationships) SetMemberTeam(v RelationshipToTeamLinks)`

SetMemberTeam sets MemberTeam field to given value.

### HasMemberTeam

`func (o *ProjectRelationships) HasMemberTeam() bool`

HasMemberTeam returns a boolean if a field has been set.

### GetMemberUser

`func (o *ProjectRelationships) GetMemberUser() UsersRelationship`

GetMemberUser returns the MemberUser field if non-nil, zero value otherwise.

### GetMemberUserOk

`func (o *ProjectRelationships) GetMemberUserOk() (*UsersRelationship, bool)`

GetMemberUserOk returns a tuple with the MemberUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemberUser

`func (o *ProjectRelationships) SetMemberUser(v UsersRelationship)`

SetMemberUser sets MemberUser field to given value.

### HasMemberUser

`func (o *ProjectRelationships) HasMemberUser() bool`

HasMemberUser returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


