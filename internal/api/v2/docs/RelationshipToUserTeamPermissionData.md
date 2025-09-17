# RelationshipToUserTeamPermissionData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the user team permission | 
**Type** | [**UserTeamPermissionType**](UserTeamPermissionType.md) |  | [default to USER_TEAM_PERMISSIONS]

## Methods

### NewRelationshipToUserTeamPermissionData

`func NewRelationshipToUserTeamPermissionData(id string, type_ UserTeamPermissionType, ) *RelationshipToUserTeamPermissionData`

NewRelationshipToUserTeamPermissionData instantiates a new RelationshipToUserTeamPermissionData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToUserTeamPermissionDataWithDefaults

`func NewRelationshipToUserTeamPermissionDataWithDefaults() *RelationshipToUserTeamPermissionData`

NewRelationshipToUserTeamPermissionDataWithDefaults instantiates a new RelationshipToUserTeamPermissionData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToUserTeamPermissionData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToUserTeamPermissionData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToUserTeamPermissionData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToUserTeamPermissionData) GetType() UserTeamPermissionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToUserTeamPermissionData) GetTypeOk() (*UserTeamPermissionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToUserTeamPermissionData) SetType(v UserTeamPermissionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


