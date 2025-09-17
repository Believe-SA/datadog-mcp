# TeamUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TeamUpdateAttributes**](TeamUpdateAttributes.md) |  | 
**Relationships** | Pointer to [**TeamUpdateRelationships**](TeamUpdateRelationships.md) |  | [optional] 
**Type** | [**TeamType**](TeamType.md) |  | [default to TEAM]

## Methods

### NewTeamUpdate

`func NewTeamUpdate(attributes TeamUpdateAttributes, type_ TeamType, ) *TeamUpdate`

NewTeamUpdate instantiates a new TeamUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamUpdateWithDefaults

`func NewTeamUpdateWithDefaults() *TeamUpdate`

NewTeamUpdateWithDefaults instantiates a new TeamUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamUpdate) GetAttributes() TeamUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamUpdate) GetAttributesOk() (*TeamUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamUpdate) SetAttributes(v TeamUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *TeamUpdate) GetRelationships() TeamUpdateRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *TeamUpdate) GetRelationshipsOk() (*TeamUpdateRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *TeamUpdate) SetRelationships(v TeamUpdateRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *TeamUpdate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *TeamUpdate) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamUpdate) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamUpdate) SetType(v TeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


