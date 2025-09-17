# SendSlackMessageAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | **string** | The channel ID. | 
**Type** | [**SendSlackMessageActionType**](SendSlackMessageActionType.md) |  | [default to SEND_SLACK_MESSAGE]
**Workspace** | **string** | The workspace ID. | 

## Methods

### NewSendSlackMessageAction

`func NewSendSlackMessageAction(channel string, type_ SendSlackMessageActionType, workspace string, ) *SendSlackMessageAction`

NewSendSlackMessageAction instantiates a new SendSlackMessageAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendSlackMessageActionWithDefaults

`func NewSendSlackMessageActionWithDefaults() *SendSlackMessageAction`

NewSendSlackMessageActionWithDefaults instantiates a new SendSlackMessageAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *SendSlackMessageAction) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *SendSlackMessageAction) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *SendSlackMessageAction) SetChannel(v string)`

SetChannel sets Channel field to given value.


### GetType

`func (o *SendSlackMessageAction) GetType() SendSlackMessageActionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SendSlackMessageAction) GetTypeOk() (*SendSlackMessageActionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SendSlackMessageAction) SetType(v SendSlackMessageActionType)`

SetType sets Type field to given value.


### GetWorkspace

`func (o *SendSlackMessageAction) GetWorkspace() string`

GetWorkspace returns the Workspace field if non-nil, zero value otherwise.

### GetWorkspaceOk

`func (o *SendSlackMessageAction) GetWorkspaceOk() (*string, bool)`

GetWorkspaceOk returns a tuple with the Workspace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspace

`func (o *SendSlackMessageAction) SetWorkspace(v string)`

SetWorkspace sets Workspace field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


