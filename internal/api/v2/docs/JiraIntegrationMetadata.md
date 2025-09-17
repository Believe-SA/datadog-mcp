# JiraIntegrationMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Issues** | [**[]JiraIntegrationMetadataIssuesItem**](JiraIntegrationMetadataIssuesItem.md) | Array of Jira issues in this integration metadata. | 

## Methods

### NewJiraIntegrationMetadata

`func NewJiraIntegrationMetadata(issues []JiraIntegrationMetadataIssuesItem, ) *JiraIntegrationMetadata`

NewJiraIntegrationMetadata instantiates a new JiraIntegrationMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJiraIntegrationMetadataWithDefaults

`func NewJiraIntegrationMetadataWithDefaults() *JiraIntegrationMetadata`

NewJiraIntegrationMetadataWithDefaults instantiates a new JiraIntegrationMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIssues

`func (o *JiraIntegrationMetadata) GetIssues() []JiraIntegrationMetadataIssuesItem`

GetIssues returns the Issues field if non-nil, zero value otherwise.

### GetIssuesOk

`func (o *JiraIntegrationMetadata) GetIssuesOk() (*[]JiraIntegrationMetadataIssuesItem, bool)`

GetIssuesOk returns a tuple with the Issues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssues

`func (o *JiraIntegrationMetadata) SetIssues(v []JiraIntegrationMetadataIssuesItem)`

SetIssues sets Issues field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


