# SlackIntegrationMetadataChannelItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChannelId** | **string** | Slack channel ID. | 
**ChannelName** | **string** | Name of the Slack channel. | 
**RedirectUrl** | **string** | URL redirecting to the Slack channel. | 
**TeamId** | Pointer to **string** | Slack team ID. | [optional] 

## Methods

### NewSlackIntegrationMetadataChannelItem

`func NewSlackIntegrationMetadataChannelItem(channelId string, channelName string, redirectUrl string, ) *SlackIntegrationMetadataChannelItem`

NewSlackIntegrationMetadataChannelItem instantiates a new SlackIntegrationMetadataChannelItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackIntegrationMetadataChannelItemWithDefaults

`func NewSlackIntegrationMetadataChannelItemWithDefaults() *SlackIntegrationMetadataChannelItem`

NewSlackIntegrationMetadataChannelItemWithDefaults instantiates a new SlackIntegrationMetadataChannelItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannelId

`func (o *SlackIntegrationMetadataChannelItem) GetChannelId() string`

GetChannelId returns the ChannelId field if non-nil, zero value otherwise.

### GetChannelIdOk

`func (o *SlackIntegrationMetadataChannelItem) GetChannelIdOk() (*string, bool)`

GetChannelIdOk returns a tuple with the ChannelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelId

`func (o *SlackIntegrationMetadataChannelItem) SetChannelId(v string)`

SetChannelId sets ChannelId field to given value.


### GetChannelName

`func (o *SlackIntegrationMetadataChannelItem) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *SlackIntegrationMetadataChannelItem) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *SlackIntegrationMetadataChannelItem) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.


### GetRedirectUrl

`func (o *SlackIntegrationMetadataChannelItem) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *SlackIntegrationMetadataChannelItem) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *SlackIntegrationMetadataChannelItem) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.


### GetTeamId

`func (o *SlackIntegrationMetadataChannelItem) GetTeamId() string`

GetTeamId returns the TeamId field if non-nil, zero value otherwise.

### GetTeamIdOk

`func (o *SlackIntegrationMetadataChannelItem) GetTeamIdOk() (*string, bool)`

GetTeamIdOk returns a tuple with the TeamId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeamId

`func (o *SlackIntegrationMetadataChannelItem) SetTeamId(v string)`

SetTeamId sets TeamId field to given value.

### HasTeamId

`func (o *SlackIntegrationMetadataChannelItem) HasTeamId() bool`

HasTeamId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


