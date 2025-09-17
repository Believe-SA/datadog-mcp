# UserTeamIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TeamAttributes**](TeamAttributes.md) |  | 
**Id** | **string** | The team&#39;s identifier | 
**Relationships** | Pointer to [**TeamRelationships**](TeamRelationships.md) |  | [optional] 
**Type** | [**TeamType**](TeamType.md) |  | [default to TEAM]

## Methods

### NewUserTeamIncluded

`func NewUserTeamIncluded(attributes TeamAttributes, id string, type_ TeamType, ) *UserTeamIncluded`

NewUserTeamIncluded instantiates a new UserTeamIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTeamIncludedWithDefaults

`func NewUserTeamIncludedWithDefaults() *UserTeamIncluded`

NewUserTeamIncludedWithDefaults instantiates a new UserTeamIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UserTeamIncluded) GetAttributes() TeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UserTeamIncluded) GetAttributesOk() (*TeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UserTeamIncluded) SetAttributes(v TeamAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *UserTeamIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UserTeamIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UserTeamIncluded) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *UserTeamIncluded) GetRelationships() TeamRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *UserTeamIncluded) GetRelationshipsOk() (*TeamRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *UserTeamIncluded) SetRelationships(v TeamRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *UserTeamIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *UserTeamIncluded) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTeamIncluded) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTeamIncluded) SetType(v TeamType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


