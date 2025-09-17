# UserTeamsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]UserTeam**](UserTeam.md) | Team memberships response data | [optional] 
**Included** | Pointer to [**[]UserTeamIncluded**](UserTeamIncluded.md) | Resources related to the team memberships | [optional] 
**Links** | Pointer to [**TeamsResponseLinks**](TeamsResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**TeamsResponseMeta**](TeamsResponseMeta.md) |  | [optional] 

## Methods

### NewUserTeamsResponse

`func NewUserTeamsResponse() *UserTeamsResponse`

NewUserTeamsResponse instantiates a new UserTeamsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamsResponseWithDefaults

`func NewUserTeamsResponseWithDefaults() *UserTeamsResponse`

NewUserTeamsResponseWithDefaults instantiates a new UserTeamsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *UserTeamsResponse) GetData() []UserTeam`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UserTeamsResponse) GetDataOk() (*[]UserTeam, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UserTeamsResponse) SetData(v []UserTeam)`

SetData sets Data field to given value.

### HasData

`func (o *UserTeamsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *UserTeamsResponse) GetIncluded() []UserTeamIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *UserTeamsResponse) GetIncludedOk() (*[]UserTeamIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *UserTeamsResponse) SetIncluded(v []UserTeamIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *UserTeamsResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetLinks

`func (o *UserTeamsResponse) GetLinks() TeamsResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *UserTeamsResponse) GetLinksOk() (*TeamsResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *UserTeamsResponse) SetLinks(v TeamsResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *UserTeamsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *UserTeamsResponse) GetMeta() TeamsResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *UserTeamsResponse) GetMetaOk() (*TeamsResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *UserTeamsResponse) SetMeta(v TeamsResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *UserTeamsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


