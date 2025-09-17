# AuthNMappingIncluded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AuthNMappingTeamAttributes**](AuthNMappingTeamAttributes.md) |  | [optional] 
**Id** | **string** | The ID of the Team. | 
**Type** | [**TeamType**](TeamType.md) |  | [default to TEAM]
**Relationships** | Pointer to [**RoleResponseRelationships**](RoleResponseRelationships.md) |  | [optional] 

## Methods

### NewAuthNMappingIncluded

`func NewAuthNMappingIncluded(id string, type_ TeamType, ) *AuthNMappingIncluded`

NewAuthNMappingIncluded instantiates a new AuthNMappingIncluded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthNMappingIncludedWithDefaults

`func NewAuthNMappingIncludedWithDefaults() *AuthNMappingIncluded`

NewAuthNMappingIncludedWithDefaults instantiates a new AuthNMappingIncluded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AuthNMappingIncluded) GetAttributes() AuthNMappingTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AuthNMappingIncluded) GetAttributesOk() (*AuthNMappingTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AuthNMappingIncluded) SetAttributes(v AuthNMappingTeamAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AuthNMappingIncluded) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AuthNMappingIncluded) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AuthNMappingIncluded) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AuthNMappingIncluded) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AuthNMappingIncluded) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AuthNMappingIncluded) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AuthNMappingIncluded) SetType(v TeamType)`

SetType sets Type field to given value.


### GetRelationships

`func (o *AuthNMappingIncluded) GetRelationships() RoleResponseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *AuthNMappingIncluded) GetRelationshipsOk() (*RoleResponseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *AuthNMappingIncluded) SetRelationships(v RoleResponseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *AuthNMappingIncluded) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


