# TeamRoutingRulesData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Specifies the unique identifier of this team routing rules record. | [optional] 
**Relationships** | Pointer to [**TeamRoutingRulesDataRelationships**](TeamRoutingRulesDataRelationships.md) |  | [optional] 
**Type** | [**TeamRoutingRulesDataType**](TeamRoutingRulesDataType.md) |  | [default to TEAM_ROUTING_RULES]

## Methods

### NewTeamRoutingRulesData

`func NewTeamRoutingRulesData(type_ TeamRoutingRulesDataType, ) *TeamRoutingRulesData`

NewTeamRoutingRulesData instantiates a new TeamRoutingRulesData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamRoutingRulesDataWithDefaults

`func NewTeamRoutingRulesDataWithDefaults() *TeamRoutingRulesData`

NewTeamRoutingRulesDataWithDefaults instantiates a new TeamRoutingRulesData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *TeamRoutingRulesData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamRoutingRulesData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamRoutingRulesData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TeamRoutingRulesData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *TeamRoutingRulesData) GetRelationships() TeamRoutingRulesDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamRoutingRulesData) GetRelationshipsOk() (*TeamRoutingRulesDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamRoutingRulesData) SetRelationships(v TeamRoutingRulesDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamRoutingRulesData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamRoutingRulesData) GetType() TeamRoutingRulesDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamRoutingRulesData) GetTypeOk() (*TeamRoutingRulesDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamRoutingRulesData) SetType(v TeamRoutingRulesDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


