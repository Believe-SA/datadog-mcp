# MSTeamsIntegrationMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Teams** | [**[]MSTeamsIntegrationMetadataTeamsItem**](MSTeamsIntegrationMetadataTeamsItem.md) | Array of Microsoft Teams in this integration metadata. | 

## Methods

### NewMSTeamsIntegrationMetadata

`func NewMSTeamsIntegrationMetadata(teams []MSTeamsIntegrationMetadataTeamsItem, ) *MSTeamsIntegrationMetadata`

NewMSTeamsIntegrationMetadata instantiates a new MSTeamsIntegrationMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMSTeamsIntegrationMetadataWithDefaults

`func NewMSTeamsIntegrationMetadataWithDefaults() *MSTeamsIntegrationMetadata`

NewMSTeamsIntegrationMetadataWithDefaults instantiates a new MSTeamsIntegrationMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTeams

`func (o *MSTeamsIntegrationMetadata) GetTeams() []MSTeamsIntegrationMetadataTeamsItem`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *MSTeamsIntegrationMetadata) GetTeamsOk() (*[]MSTeamsIntegrationMetadataTeamsItem, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *MSTeamsIntegrationMetadata) SetTeams(v []MSTeamsIntegrationMetadataTeamsItem)`

SetTeams sets Teams field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


