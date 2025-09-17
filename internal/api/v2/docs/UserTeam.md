# UserTeam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UserTeamAttributes**](UserTeamAttributes.md) |  | [optional] 
**Id** | **string** | The ID of a user&#39;s relationship with a team | 
**Relationships** | Pointer to [**UserTeamRelationships**](UserTeamRelationships.md) |  | [optional] 
**Type** | [**UserTeamType**](UserTeamType.md) |  | [default to TEAM_MEMBERSHIPS]

## Methods

### NewUserTeam

`func NewUserTeam(id string, type_ UserTeamType, ) *UserTeam`

NewUserTeam instantiates a new UserTeam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamWithDefaults

`func NewUserTeamWithDefaults() *UserTeam`

NewUserTeamWithDefaults instantiates a new UserTeam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UserTeam) GetAttributes() UserTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UserTeam) GetAttributesOk() (*UserTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UserTeam) SetAttributes(v UserTeamAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UserTeam) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *UserTeam) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UserTeam) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UserTeam) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *UserTeam) GetRelationships() UserTeamRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *UserTeam) GetRelationshipsOk() (*UserTeamRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *UserTeam) SetRelationships(v UserTeamRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *UserTeam) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *UserTeam) GetType() UserTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTeam) GetTypeOk() (*UserTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTeam) SetType(v UserTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


