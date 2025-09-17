# RelationshipToTeamData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier of the team. | [optional] 
**Type** | Pointer to [**TeamType**](TeamType.md) |  | [optional] [default to TEAM]

## Methods

### NewRelationshipToTeamData

`func NewRelationshipToTeamData() *RelationshipToTeamData`

NewRelationshipToTeamData instantiates a new RelationshipToTeamData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToTeamDataWithDefaults

`func NewRelationshipToTeamDataWithDefaults() *RelationshipToTeamData`

NewRelationshipToTeamDataWithDefaults instantiates a new RelationshipToTeamData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToTeamData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToTeamData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToTeamData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RelationshipToTeamData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RelationshipToTeamData) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToTeamData) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToTeamData) SetType(v TeamType)`

SetType sets Type field to given value.

### HasType

`func (o *RelationshipToTeamData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


