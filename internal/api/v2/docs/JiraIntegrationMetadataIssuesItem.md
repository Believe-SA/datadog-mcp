# JiraIntegrationMetadataIssuesItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Account** | **string** | URL of issue&#39;s Jira account. | 
**IssueKey** | Pointer to **string** | Jira issue&#39;s issue key. | [optional] 
**IssuetypeId** | Pointer to **string** | Jira issue&#39;s issue type. | [optional] 
**ProjectKey** | **string** | Jira issue&#39;s project keys. | 
**RedirectUrl** | Pointer to **string** | URL redirecting to the Jira issue. | [optional] 

## Methods

### NewJiraIntegrationMetadataIssuesItem

`func NewJiraIntegrationMetadataIssuesItem(account string, projectKey string, ) *JiraIntegrationMetadataIssuesItem`

NewJiraIntegrationMetadataIssuesItem instantiates a new JiraIntegrationMetadataIssuesItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJiraIntegrationMetadataIssuesItemWithDefaults

`func NewJiraIntegrationMetadataIssuesItemWithDefaults() *JiraIntegrationMetadataIssuesItem`

NewJiraIntegrationMetadataIssuesItemWithDefaults instantiates a new JiraIntegrationMetadataIssuesItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccount

`func (o *JiraIntegrationMetadataIssuesItem) GetAccount() string`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *JiraIntegrationMetadataIssuesItem) GetAccountOk() (*string, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *JiraIntegrationMetadataIssuesItem) SetAccount(v string)`

SetAccount sets Account field to given value.


### GetIssueKey

`func (o *JiraIntegrationMetadataIssuesItem) GetIssueKey() string`

GetIssueKey returns the IssueKey field if non-nil, zero value otherwise.

### GetIssueKeyOk

`func (o *JiraIntegrationMetadataIssuesItem) GetIssueKeyOk() (*string, bool)`

GetIssueKeyOk returns a tuple with the IssueKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssueKey

`func (o *JiraIntegrationMetadataIssuesItem) SetIssueKey(v string)`

SetIssueKey sets IssueKey field to given value.

### HasIssueKey

`func (o *JiraIntegrationMetadataIssuesItem) HasIssueKey() bool`

HasIssueKey returns a boolean if a field has been set.

### GetIssuetypeId

`func (o *JiraIntegrationMetadataIssuesItem) GetIssuetypeId() string`

GetIssuetypeId returns the IssuetypeId field if non-nil, zero value otherwise.

### GetIssuetypeIdOk

`func (o *JiraIntegrationMetadataIssuesItem) GetIssuetypeIdOk() (*string, bool)`

GetIssuetypeIdOk returns a tuple with the IssuetypeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuetypeId

`func (o *JiraIntegrationMetadataIssuesItem) SetIssuetypeId(v string)`

SetIssuetypeId sets IssuetypeId field to given value.

### HasIssuetypeId

`func (o *JiraIntegrationMetadataIssuesItem) HasIssuetypeId() bool`

HasIssuetypeId returns a boolean if a field has been set.

### GetProjectKey

`func (o *JiraIntegrationMetadataIssuesItem) GetProjectKey() string`

GetProjectKey returns the ProjectKey field if non-nil, zero value otherwise.

### GetProjectKeyOk

`func (o *JiraIntegrationMetadataIssuesItem) GetProjectKeyOk() (*string, bool)`

GetProjectKeyOk returns a tuple with the ProjectKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectKey

`func (o *JiraIntegrationMetadataIssuesItem) SetProjectKey(v string)`

SetProjectKey sets ProjectKey field to given value.


### GetRedirectUrl

`func (o *JiraIntegrationMetadataIssuesItem) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *JiraIntegrationMetadataIssuesItem) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *JiraIntegrationMetadataIssuesItem) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.

### HasRedirectUrl

`func (o *JiraIntegrationMetadataIssuesItem) HasRedirectUrl() bool`

HasRedirectUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


