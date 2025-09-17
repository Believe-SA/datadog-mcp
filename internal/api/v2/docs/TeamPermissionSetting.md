# TeamPermissionSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**TeamPermissionSettingAttributes**](TeamPermissionSettingAttributes.md) |  | [optional] 
**Id** | **string** | The team permission setting&#39;s identifier | 
**Type** | [**TeamPermissionSettingType**](TeamPermissionSettingType.md) |  | [default to TEAM_PERMISSION_SETTINGS]

## Methods

### NewTeamPermissionSetting

`func NewTeamPermissionSetting(id string, type_ TeamPermissionSettingType, ) *TeamPermissionSetting`

NewTeamPermissionSetting instantiates a new TeamPermissionSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamPermissionSettingWithDefaults

`func NewTeamPermissionSettingWithDefaults() *TeamPermissionSetting`

NewTeamPermissionSettingWithDefaults instantiates a new TeamPermissionSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamPermissionSetting) GetAttributes() TeamPermissionSettingAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamPermissionSetting) GetAttributesOk() (*TeamPermissionSettingAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamPermissionSetting) SetAttributes(v TeamPermissionSettingAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TeamPermissionSetting) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *TeamPermissionSetting) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamPermissionSetting) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamPermissionSetting) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *TeamPermissionSetting) GetType() TeamPermissionSettingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamPermissionSetting) GetTypeOk() (*TeamPermissionSettingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamPermissionSetting) SetType(v TeamPermissionSettingType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


