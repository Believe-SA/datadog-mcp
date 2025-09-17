# UserTeamCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UserTeamAttributes**](UserTeamAttributes.md) |  | [optional] 
**Relationships** | Pointer to [**UserTeamRelationships**](UserTeamRelationships.md) |  | [optional] 
**Type** | [**UserTeamType**](UserTeamType.md) |  | [default to TEAM_MEMBERSHIPS]

## Methods

### NewUserTeamCreate

`func NewUserTeamCreate(type_ UserTeamType, ) *UserTeamCreate`

NewUserTeamCreate instantiates a new UserTeamCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamCreateWithDefaults

`func NewUserTeamCreateWithDefaults() *UserTeamCreate`

NewUserTeamCreateWithDefaults instantiates a new UserTeamCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UserTeamCreate) GetAttributes() UserTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UserTeamCreate) GetAttributesOk() (*UserTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UserTeamCreate) SetAttributes(v UserTeamAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UserTeamCreate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetRelationships

`func (o *UserTeamCreate) GetRelationships() UserTeamRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *UserTeamCreate) GetRelationshipsOk() (*UserTeamRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *UserTeamCreate) SetRelationships(v UserTeamRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *UserTeamCreate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *UserTeamCreate) GetType() UserTeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTeamCreate) GetTypeOk() (*UserTeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTeamCreate) SetType(v UserTeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


