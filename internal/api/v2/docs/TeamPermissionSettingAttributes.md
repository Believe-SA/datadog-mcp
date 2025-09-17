# TeamPermissionSettingAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | Pointer to [**TeamPermissionSettingSerializerAction**](TeamPermissionSettingSerializerAction.md) |  | [optional] 
**Editable** | Pointer to **bool** | Whether or not the permission setting is editable by the current user | [optional] [readonly] 
**Options** | Pointer to [**[]TeamPermissionSettingValue**](TeamPermissionSettingValue.md) | Possible values for action | [optional] [readonly] 
**Title** | Pointer to **string** | The team permission name | [optional] [readonly] 
**Value** | Pointer to [**TeamPermissionSettingValue**](TeamPermissionSettingValue.md) |  | [optional] 

## Methods

### NewTeamPermissionSettingAttributes

`func NewTeamPermissionSettingAttributes() *TeamPermissionSettingAttributes`

NewTeamPermissionSettingAttributes instantiates a new TeamPermissionSettingAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamPermissionSettingAttributesWithDefaults

`func NewTeamPermissionSettingAttributesWithDefaults() *TeamPermissionSettingAttributes`

NewTeamPermissionSettingAttributesWithDefaults instantiates a new TeamPermissionSettingAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *TeamPermissionSettingAttributes) GetAction() TeamPermissionSettingSerializerAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *TeamPermissionSettingAttributes) GetActionOk() (*TeamPermissionSettingSerializerAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *TeamPermissionSettingAttributes) SetAction(v TeamPermissionSettingSerializerAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *TeamPermissionSettingAttributes) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetEditable

`func (o *TeamPermissionSettingAttributes) GetEditable() bool`

GetEditable returns the Editable field if non-nil, zero value otherwise.

### GetEditableOk

`func (o *TeamPermissionSettingAttributes) GetEditableOk() (*bool, bool)`

GetEditableOk returns a tuple with the Editable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditable

`func (o *TeamPermissionSettingAttributes) SetEditable(v bool)`

SetEditable sets Editable field to given value.

### HasEditable

`func (o *TeamPermissionSettingAttributes) HasEditable() bool`

HasEditable returns a boolean if a field has been set.

### GetOptions

`func (o *TeamPermissionSettingAttributes) GetOptions() []TeamPermissionSettingValue`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *TeamPermissionSettingAttributes) GetOptionsOk() (*[]TeamPermissionSettingValue, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *TeamPermissionSettingAttributes) SetOptions(v []TeamPermissionSettingValue)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *TeamPermissionSettingAttributes) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetTitle

`func (o *TeamPermissionSettingAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *TeamPermissionSettingAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *TeamPermissionSettingAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *TeamPermissionSettingAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetValue

`func (o *TeamPermissionSettingAttributes) GetValue() TeamPermissionSettingValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *TeamPermissionSettingAttributes) GetValueOk() (*TeamPermissionSettingValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *TeamPermissionSettingAttributes) SetValue(v TeamPermissionSettingValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *TeamPermissionSettingAttributes) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


