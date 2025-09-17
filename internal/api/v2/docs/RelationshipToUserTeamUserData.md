# RelationshipToUserTeamUserData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the user associated with the team | 
**Type** | [**UserTeamUserType**](UserTeamUserType.md) |  | [default to USERS]

## Methods

### NewRelationshipToUserTeamUserData

`func NewRelationshipToUserTeamUserData(id string, type_ UserTeamUserType, ) *RelationshipToUserTeamUserData`

NewRelationshipToUserTeamUserData instantiates a new RelationshipToUserTeamUserData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToUserTeamUserDataWithDefaults

`func NewRelationshipToUserTeamUserDataWithDefaults() *RelationshipToUserTeamUserData`

NewRelationshipToUserTeamUserDataWithDefaults instantiates a new RelationshipToUserTeamUserData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToUserTeamUserData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToUserTeamUserData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToUserTeamUserData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToUserTeamUserData) GetType() UserTeamUserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToUserTeamUserData) GetTypeOk() (*UserTeamUserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToUserTeamUserData) SetType(v UserTeamUserType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


