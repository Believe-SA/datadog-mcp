# RoutingRuleAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | **string** | The channel ID. | 
**Type** | [**SendTeamsMessageActionType**](SendTeamsMessageActionType.md) |  | [default to SEND_TEAMS_MESSAGE]
**Workspace** | **string** | The workspace ID. | 
**Team** | **string** | The team ID. | 
**Tenant** | **string** | The tenant ID. | 

## Methods

### NewRoutingRuleAction

`func NewRoutingRuleAction(channel string, type_ SendTeamsMessageActionType, workspace string, team string, tenant string, ) *RoutingRuleAction`

NewRoutingRuleAction instantiates a new RoutingRuleAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoutingRuleActionWithDefaults

`func NewRoutingRuleActionWithDefaults() *RoutingRuleAction`

NewRoutingRuleActionWithDefaults instantiates a new RoutingRuleAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *RoutingRuleAction) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *RoutingRuleAction) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *RoutingRuleAction) SetChannel(v string)`

SetChannel sets Channel field to given value.


### GetType

`func (o *RoutingRuleAction) GetType() SendTeamsMessageActionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RoutingRuleAction) GetTypeOk() (*SendTeamsMessageActionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RoutingRuleAction) SetType(v SendTeamsMessageActionType)`

SetType sets Type field to given value.


### GetWorkspace

`func (o *RoutingRuleAction) GetWorkspace() string`

GetWorkspace returns the Workspace field if non-nil, zero value otherwise.

### GetWorkspaceOk

`func (o *RoutingRuleAction) GetWorkspaceOk() (*string, bool)`

GetWorkspaceOk returns a tuple with the Workspace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspace

`func (o *RoutingRuleAction) SetWorkspace(v string)`

SetWorkspace sets Workspace field to given value.


### GetTeam

`func (o *RoutingRuleAction) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *RoutingRuleAction) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *RoutingRuleAction) SetTeam(v string)`

SetTeam sets Team field to given value.


### GetTenant

`func (o *RoutingRuleAction) GetTenant() string`

GetTenant returns the Tenant field if non-nil, zero value otherwise.

### GetTenantOk

`func (o *RoutingRuleAction) GetTenantOk() (*string, bool)`

GetTenantOk returns a tuple with the Tenant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenant

`func (o *RoutingRuleAction) SetTenant(v string)`

SetTenant sets Tenant field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


