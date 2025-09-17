# TeamRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TeamLinks** | Pointer to [**RelationshipToTeamLinks**](RelationshipToTeamLinks.md) |  | [optional] 
**UserTeamPermissions** | Pointer to [**RelationshipToUserTeamPermission**](RelationshipToUserTeamPermission.md) |  | [optional] 

## Methods

### NewTeamRelationships

`func NewTeamRelationships() *TeamRelationships`

NewTeamRelationships instantiates a new TeamRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamRelationshipsWithDefaults

`func NewTeamRelationshipsWithDefaults() *TeamRelationships`

NewTeamRelationshipsWithDefaults instantiates a new TeamRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTeamLinks

`func (o *TeamRelationships) GetTeamLinks() RelationshipToTeamLinks`

GetTeamLinks returns the TeamLinks field if non-nil, zero value otherwise.

### GetTeamLinksOk

`func (o *TeamRelationships) GetTeamLinksOk() (*RelationshipToTeamLinks, bool)`

GetTeamLinksOk returns a tuple with the TeamLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeamLinks

`func (o *TeamRelationships) SetTeamLinks(v RelationshipToTeamLinks)`

SetTeamLinks sets TeamLinks field to given value.

### HasTeamLinks

`func (o *TeamRelationships) HasTeamLinks() bool`

HasTeamLinks returns a boolean if a field has been set.

### GetUserTeamPermissions

`func (o *TeamRelationships) GetUserTeamPermissions() RelationshipToUserTeamPermission`

GetUserTeamPermissions returns the UserTeamPermissions field if non-nil, zero value otherwise.

### GetUserTeamPermissionsOk

`func (o *TeamRelationships) GetUserTeamPermissionsOk() (*RelationshipToUserTeamPermission, bool)`

GetUserTeamPermissionsOk returns a tuple with the UserTeamPermissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserTeamPermissions

`func (o *TeamRelationships) SetUserTeamPermissions(v RelationshipToUserTeamPermission)`

SetUserTeamPermissions sets UserTeamPermissions field to given value.

### HasUserTeamPermissions

`func (o *TeamRelationships) HasUserTeamPermissions() bool`

HasUserTeamPermissions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


