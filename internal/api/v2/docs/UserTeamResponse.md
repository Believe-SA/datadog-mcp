# UserTeamResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**UserTeam**](UserTeam.md) |  | [optional] 
**Included** | Pointer to [**[]UserTeamIncluded**](UserTeamIncluded.md) | Resources related to the team memberships | [optional] 

## Methods

### NewUserTeamResponse

`func NewUserTeamResponse() *UserTeamResponse`

NewUserTeamResponse instantiates a new UserTeamResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamResponseWithDefaults

`func NewUserTeamResponseWithDefaults() *UserTeamResponse`

NewUserTeamResponseWithDefaults instantiates a new UserTeamResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *UserTeamResponse) GetData() UserTeam`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UserTeamResponse) GetDataOk() (*UserTeam, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UserTeamResponse) SetData(v UserTeam)`

SetData sets Data field to given value.

### HasData

`func (o *UserTeamResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *UserTeamResponse) GetIncluded() []UserTeamIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *UserTeamResponse) GetIncludedOk() (*[]UserTeamIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *UserTeamResponse) SetIncluded(v []UserTeamIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *UserTeamResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


