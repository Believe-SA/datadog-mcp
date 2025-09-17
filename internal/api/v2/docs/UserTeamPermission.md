# UserTeamPermission

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UserTeamPermissionAttributes**](UserTeamPermissionAttributes.md) |  | [optional] 
**Id** | **string** | The user team permission&#39;s identifier | 
**Type** | [**UserTeamPermissionType**](UserTeamPermissionType.md) |  | [default to USER_TEAM_PERMISSIONS]

## Methods

### NewUserTeamPermission

`func NewUserTeamPermission(id string, type_ UserTeamPermissionType, ) *UserTeamPermission`

NewUserTeamPermission instantiates a new UserTeamPermission object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamPermissionWithDefaults

`func NewUserTeamPermissionWithDefaults() *UserTeamPermission`

NewUserTeamPermissionWithDefaults instantiates a new UserTeamPermission object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UserTeamPermission) GetAttributes() UserTeamPermissionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UserTeamPermission) GetAttributesOk() (*UserTeamPermissionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UserTeamPermission) SetAttributes(v UserTeamPermissionAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UserTeamPermission) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *UserTeamPermission) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UserTeamPermission) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UserTeamPermission) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *UserTeamPermission) GetType() UserTeamPermissionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTeamPermission) GetTypeOk() (*UserTeamPermissionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTeamPermission) SetType(v UserTeamPermissionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


