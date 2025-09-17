# TeamCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TeamCreateAttributes**](TeamCreateAttributes.md) |  | 
**Relationships** | Pointer to [**TeamCreateRelationships**](TeamCreateRelationships.md) |  | [optional] 
**Type** | [**TeamType**](TeamType.md) |  | [default to TEAM]

## Methods

### NewTeamCreate

`func NewTeamCreate(attributes TeamCreateAttributes, type_ TeamType, ) *TeamCreate`

NewTeamCreate instantiates a new TeamCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamCreateWithDefaults

`func NewTeamCreateWithDefaults() *TeamCreate`

NewTeamCreateWithDefaults instantiates a new TeamCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamCreate) GetAttributes() TeamCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamCreate) GetAttributesOk() (*TeamCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamCreate) SetAttributes(v TeamCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *TeamCreate) GetRelationships() TeamCreateRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamCreate) GetRelationshipsOk() (*TeamCreateRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamCreate) SetRelationships(v TeamCreateRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamCreate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamCreate) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamCreate) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamCreate) SetType(v TeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


