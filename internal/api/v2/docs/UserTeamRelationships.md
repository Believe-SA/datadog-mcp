# UserTeamRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Team** | Pointer to [**RelationshipToUserTeamTeam**](RelationshipToUserTeamTeam.md) |  | [optional] 
**User** | Pointer to [**RelationshipToUserTeamUser**](RelationshipToUserTeamUser.md) |  | [optional] 

## Methods

### NewUserTeamRelationships

`func NewUserTeamRelationships() *UserTeamRelationships`

NewUserTeamRelationships instantiates a new UserTeamRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamRelationshipsWithDefaults

`func NewUserTeamRelationshipsWithDefaults() *UserTeamRelationships`

NewUserTeamRelationshipsWithDefaults instantiates a new UserTeamRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTeam

`func (o *UserTeamRelationships) GetTeam() RelationshipToUserTeamTeam`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *UserTeamRelationships) GetTeamOk() (*RelationshipToUserTeamTeam, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *UserTeamRelationships) SetTeam(v RelationshipToUserTeamTeam)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *UserTeamRelationships) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetUser

`func (o *UserTeamRelationships) GetUser() RelationshipToUserTeamUser`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *UserTeamRelationships) GetUserOk() (*RelationshipToUserTeamUser, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *UserTeamRelationships) SetUser(v RelationshipToUserTeamUser)`

SetUser sets User field to given value.

### HasUser

`func (o *UserTeamRelationships) HasUser() bool`

HasUser returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


