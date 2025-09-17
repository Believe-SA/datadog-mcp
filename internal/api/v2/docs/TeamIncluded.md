# TeamIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**UserTeamPermissionAttributes**](UserTeamPermissionAttributes.md) |  | 
**Id** | **string** | The user team permission&#39;s identifier | 
**Relationships** | Pointer to [**UserResponseRelationships**](UserResponseRelationships.md) |  | [optional] 
**Type** | [**UserTeamPermissionType**](UserTeamPermissionType.md) |  | [default to USER_TEAM_PERMISSIONS]

## Methods

### NewTeamIncluded

`func NewTeamIncluded(attributes UserTeamPermissionAttributes, id string, type_ UserTeamPermissionType, ) *TeamIncluded`

NewTeamIncluded instantiates a new TeamIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamIncludedWithDefaults

`func NewTeamIncludedWithDefaults() *TeamIncluded`

NewTeamIncludedWithDefaults instantiates a new TeamIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamIncluded) GetAttributes() UserTeamPermissionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamIncluded) GetAttributesOk() (*UserTeamPermissionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamIncluded) SetAttributes(v UserTeamPermissionAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *TeamIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamIncluded) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *TeamIncluded) GetRelationships() UserResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamIncluded) GetRelationshipsOk() (*UserResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamIncluded) SetRelationships(v UserResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamIncluded) GetType() UserTeamPermissionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamIncluded) GetTypeOk() (*UserTeamPermissionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamIncluded) SetType(v UserTeamPermissionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


