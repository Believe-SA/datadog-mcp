# UserTeamPermissionAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Permissions** | Pointer to **map[string]interface{}** | Object of team permission actions and boolean values that a logged in user can perform on this team. | [optional] [readonly] 

## Methods

### NewUserTeamPermissionAttributes

`func NewUserTeamPermissionAttributes() *UserTeamPermissionAttributes`

NewUserTeamPermissionAttributes instantiates a new UserTeamPermissionAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamPermissionAttributesWithDefaults

`func NewUserTeamPermissionAttributesWithDefaults() *UserTeamPermissionAttributes`

NewUserTeamPermissionAttributesWithDefaults instantiates a new UserTeamPermissionAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPermissions

`func (o *UserTeamPermissionAttributes) GetPermissions() map[string]interface{}`

GetPermissions returns the Permissions field if non-nil, zero value otherwise.

### GetPermissionsOk

`func (o *UserTeamPermissionAttributes) GetPermissionsOk() (*map[string]interface{}, bool)`

GetPermissionsOk returns a tuple with the Permissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissions

`func (o *UserTeamPermissionAttributes) SetPermissions(v map[string]interface{})`

SetPermissions sets Permissions field to given value.

### HasPermissions

`func (o *UserTeamPermissionAttributes) HasPermissions() bool`

HasPermissions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


