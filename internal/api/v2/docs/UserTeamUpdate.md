# UserTeamUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UserTeamAttributes**](UserTeamAttributes.md) |  | [optional] 
**Type** | [**UserTeamType**](UserTeamType.md) |  | [default to TEAM_MEMBERSHIPS]

## Methods

### NewUserTeamUpdate

`func NewUserTeamUpdate(type_ UserTeamType, ) *UserTeamUpdate`

NewUserTeamUpdate instantiates a new UserTeamUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamUpdateWithDefaults

`func NewUserTeamUpdateWithDefaults() *UserTeamUpdate`

NewUserTeamUpdateWithDefaults instantiates a new UserTeamUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UserTeamUpdate) GetAttributes() UserTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UserTeamUpdate) GetAttributesOk() (*UserTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UserTeamUpdate) SetAttributes(v UserTeamAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UserTeamUpdate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *UserTeamUpdate) GetType() UserTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTeamUpdate) GetTypeOk() (*UserTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTeamUpdate) SetType(v UserTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


