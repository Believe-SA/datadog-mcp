# TeamPermissionSettingUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**TeamPermissionSettingUpdateAttributes**](TeamPermissionSettingUpdateAttributes.md) |  | [optional] 
**Type** | [**TeamPermissionSettingType**](TeamPermissionSettingType.md) |  | [default to TEAM_PERMISSION_SETTINGS]

## Methods

### NewTeamPermissionSettingUpdate

`func NewTeamPermissionSettingUpdate(type_ TeamPermissionSettingType, ) *TeamPermissionSettingUpdate`

NewTeamPermissionSettingUpdate instantiates a new TeamPermissionSettingUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamPermissionSettingUpdateWithDefaults

`func NewTeamPermissionSettingUpdateWithDefaults() *TeamPermissionSettingUpdate`

NewTeamPermissionSettingUpdateWithDefaults instantiates a new TeamPermissionSettingUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamPermissionSettingUpdate) GetAttributes() TeamPermissionSettingUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamPermissionSettingUpdate) GetAttributesOk() (*TeamPermissionSettingUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamPermissionSettingUpdate) SetAttributes(v TeamPermissionSettingUpdateAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TeamPermissionSettingUpdate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *TeamPermissionSettingUpdate) GetType() TeamPermissionSettingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamPermissionSettingUpdate) GetTypeOk() (*TeamPermissionSettingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamPermissionSettingUpdate) SetType(v TeamPermissionSettingType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


