# IncidentIntegrationMetadataMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channels** | [**[]SlackIntegrationMetadataChannelItem**](SlackIntegrationMetadataChannelItem.md) | Array of Slack channels in this integration metadata. | 
**Issues** | [**[]JiraIntegrationMetadataIssuesItem**](JiraIntegrationMetadataIssuesItem.md) | Array of Jira issues in this integration metadata. | 
**Teams** | [**[]MSTeamsIntegrationMetadataTeamsItem**](MSTeamsIntegrationMetadataTeamsItem.md) | Array of Microsoft Teams in this integration metadata. | 

## Methods

### NewIncidentIntegrationMetadataMetadata

`func NewIncidentIntegrationMetadataMetadata(channels []SlackIntegrationMetadataChannelItem, issues []JiraIntegrationMetadataIssuesItem, teams []MSTeamsIntegrationMetadataTeamsItem, ) *IncidentIntegrationMetadataMetadata`

NewIncidentIntegrationMetadataMetadata instantiates a new IncidentIntegrationMetadataMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataMetadataWithDefaults

`func NewIncidentIntegrationMetadataMetadataWithDefaults() *IncidentIntegrationMetadataMetadata`

NewIncidentIntegrationMetadataMetadataWithDefaults instantiates a new IncidentIntegrationMetadataMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannels

`func (o *IncidentIntegrationMetadataMetadata) GetChannels() []SlackIntegrationMetadataChannelItem`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *IncidentIntegrationMetadataMetadata) GetChannelsOk() (*[]SlackIntegrationMetadataChannelItem, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *IncidentIntegrationMetadataMetadata) SetChannels(v []SlackIntegrationMetadataChannelItem)`

SetChannels sets Channels field to given value.


### GetIssues

`func (o *IncidentIntegrationMetadataMetadata) GetIssues() []JiraIntegrationMetadataIssuesItem`

GetIssues returns the Issues field if non-nil, zero value otherwise.

### GetIssuesOk

`func (o *IncidentIntegrationMetadataMetadata) GetIssuesOk() (*[]JiraIntegrationMetadataIssuesItem, bool)`

GetIssuesOk returns a tuple with the Issues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssues

`func (o *IncidentIntegrationMetadataMetadata) SetIssues(v []JiraIntegrationMetadataIssuesItem)`

SetIssues sets Issues field to given value.


### GetTeams

`func (o *IncidentIntegrationMetadataMetadata) GetTeams() []MSTeamsIntegrationMetadataTeamsItem`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *IncidentIntegrationMetadataMetadata) GetTeamsOk() (*[]MSTeamsIntegrationMetadataTeamsItem, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *IncidentIntegrationMetadataMetadata) SetTeams(v []MSTeamsIntegrationMetadataTeamsItem)`

SetTeams sets Teams field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


