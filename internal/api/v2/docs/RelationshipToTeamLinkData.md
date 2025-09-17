# RelationshipToTeamLinkData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The team link&#39;s identifier | 
**Type** | [**TeamLinkType**](TeamLinkType.md) |  | [default to TEAM_LINKS]

## Methods

### NewRelationshipToTeamLinkData

`func NewRelationshipToTeamLinkData(id string, type_ TeamLinkType, ) *RelationshipToTeamLinkData`

NewRelationshipToTeamLinkData instantiates a new RelationshipToTeamLinkData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToTeamLinkDataWithDefaults

`func NewRelationshipToTeamLinkDataWithDefaults() *RelationshipToTeamLinkData`

NewRelationshipToTeamLinkDataWithDefaults instantiates a new RelationshipToTeamLinkData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToTeamLinkData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToTeamLinkData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToTeamLinkData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToTeamLinkData) GetType() TeamLinkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToTeamLinkData) GetTypeOk() (*TeamLinkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToTeamLinkData) SetType(v TeamLinkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


