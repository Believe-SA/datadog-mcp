# SendTeamsMessageAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | **string** | The channel ID. | 
**Team** | **string** | The team ID. | 
**Tenant** | **string** | The tenant ID. | 
**Type** | [**SendTeamsMessageActionType**](SendTeamsMessageActionType.md) |  | [default to SEND_TEAMS_MESSAGE]

## Methods

### NewSendTeamsMessageAction

`func NewSendTeamsMessageAction(channel string, team string, tenant string, type_ SendTeamsMessageActionType, ) *SendTeamsMessageAction`

NewSendTeamsMessageAction instantiates a new SendTeamsMessageAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendTeamsMessageActionWithDefaults

`func NewSendTeamsMessageActionWithDefaults() *SendTeamsMessageAction`

NewSendTeamsMessageActionWithDefaults instantiates a new SendTeamsMessageAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *SendTeamsMessageAction) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *SendTeamsMessageAction) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *SendTeamsMessageAction) SetChannel(v string)`

SetChannel sets Channel field to given value.


### GetTeam

`func (o *SendTeamsMessageAction) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *SendTeamsMessageAction) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *SendTeamsMessageAction) SetTeam(v string)`

SetTeam sets Team field to given value.


### GetTenant

`func (o *SendTeamsMessageAction) GetTenant() string`

GetTenant returns the Tenant field if non-nil, zero value otherwise.

### GetTenantOk

`func (o *SendTeamsMessageAction) GetTenantOk() (*string, bool)`

GetTenantOk returns a tuple with the Tenant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenant

`func (o *SendTeamsMessageAction) SetTenant(v string)`

SetTenant sets Tenant field to given value.


### GetType

`func (o *SendTeamsMessageAction) GetType() SendTeamsMessageActionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SendTeamsMessageAction) GetTypeOk() (*SendTeamsMessageActionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SendTeamsMessageAction) SetType(v SendTeamsMessageActionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


