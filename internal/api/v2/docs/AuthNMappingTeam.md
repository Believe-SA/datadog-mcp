# AuthNMappingTeam

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AuthNMappingTeamAttributes**](AuthNMappingTeamAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the Team. | [optional] 
**Type** | Pointer to [**TeamType**](TeamType.md) |  | [optional] [default to TEAM]

## Methods

### NewAuthNMappingTeam

`func NewAuthNMappingTeam() *AuthNMappingTeam`

NewAuthNMappingTeam instantiates a new AuthNMappingTeam object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthNMappingTeamWithDefaults

`func NewAuthNMappingTeamWithDefaults() *AuthNMappingTeam`

NewAuthNMappingTeamWithDefaults instantiates a new AuthNMappingTeam object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AuthNMappingTeam) GetAttributes() AuthNMappingTeamAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AuthNMappingTeam) GetAttributesOk() (*AuthNMappingTeamAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AuthNMappingTeam) SetAttributes(v AuthNMappingTeamAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AuthNMappingTeam) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AuthNMappingTeam) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AuthNMappingTeam) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AuthNMappingTeam) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AuthNMappingTeam) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AuthNMappingTeam) GetType() TeamType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AuthNMappingTeam) GetTypeOk() (*TeamType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AuthNMappingTeam) SetType(v TeamType)`

SetType sets Type field to given value.

### HasType

`func (o *AuthNMappingTeam) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


