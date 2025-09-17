# TeamOnCallRespondersData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier of the on-call responder configuration. | [optional] 
**Relationships** | Pointer to [**TeamOnCallRespondersDataRelationships**](TeamOnCallRespondersDataRelationships.md) |  | [optional] 
**Type** | [**TeamOnCallRespondersDataType**](TeamOnCallRespondersDataType.md) |  | [default to TEAM_ONCALL_RESPONDERS]

## Methods

### NewTeamOnCallRespondersData

`func NewTeamOnCallRespondersData(type_ TeamOnCallRespondersDataType, ) *TeamOnCallRespondersData`

NewTeamOnCallRespondersData instantiates a new TeamOnCallRespondersData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamOnCallRespondersDataWithDefaults

`func NewTeamOnCallRespondersDataWithDefaults() *TeamOnCallRespondersData`

NewTeamOnCallRespondersDataWithDefaults instantiates a new TeamOnCallRespondersData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *TeamOnCallRespondersData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamOnCallRespondersData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamOnCallRespondersData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TeamOnCallRespondersData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *TeamOnCallRespondersData) GetRelationships() TeamOnCallRespondersDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamOnCallRespondersData) GetRelationshipsOk() (*TeamOnCallRespondersDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamOnCallRespondersData) SetRelationships(v TeamOnCallRespondersDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamOnCallRespondersData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamOnCallRespondersData) GetType() TeamOnCallRespondersDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamOnCallRespondersData) GetTypeOk() (*TeamOnCallRespondersDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamOnCallRespondersData) SetType(v TeamOnCallRespondersDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


