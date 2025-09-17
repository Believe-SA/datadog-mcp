# TeamCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Avatar** | Pointer to **NullableString** | Unicode representation of the avatar for the team, limited to a single grapheme | [optional] 
**Banner** | Pointer to **NullableInt64** | Banner selection for the team | [optional] 
**Description** | Pointer to **string** | Free-form markdown description/content for the team&#39;s homepage | [optional] 
**Handle** | **string** | The team&#39;s identifier | 
**HiddenModules** | Pointer to **[]string** | Collection of hidden modules for the team | [optional] 
**Name** | **string** | The name of the team | 
**VisibleModules** | Pointer to **[]string** | Collection of visible modules for the team | [optional] 

## Methods

### NewTeamCreateAttributes

`func NewTeamCreateAttributes(handle string, name string, ) *TeamCreateAttributes`

NewTeamCreateAttributes instantiates a new TeamCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamCreateAttributesWithDefaults

`func NewTeamCreateAttributesWithDefaults() *TeamCreateAttributes`

NewTeamCreateAttributesWithDefaults instantiates a new TeamCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvatar

`func (o *TeamCreateAttributes) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *TeamCreateAttributes) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *TeamCreateAttributes) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *TeamCreateAttributes) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *TeamCreateAttributes) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *TeamCreateAttributes) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetBanner

`func (o *TeamCreateAttributes) GetBanner() int64`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *TeamCreateAttributes) GetBannerOk() (*int64, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *TeamCreateAttributes) SetBanner(v int64)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *TeamCreateAttributes) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### SetBannerNil

`func (o *TeamCreateAttributes) SetBannerNil(b bool)`

 SetBannerNil sets the value for Banner to be an explicit nil

### UnsetBanner
`func (o *TeamCreateAttributes) UnsetBanner()`

UnsetBanner ensures that no value is present for Banner, not even an explicit nil
### GetDescription

`func (o *TeamCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TeamCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TeamCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TeamCreateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetHandle

`func (o *TeamCreateAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *TeamCreateAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *TeamCreateAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.


### GetHiddenModules

`func (o *TeamCreateAttributes) GetHiddenModules() []string`

GetHiddenModules returns the HiddenModules field if non-nil, zero value otherwise.

### GetHiddenModulesOk

`func (o *TeamCreateAttributes) GetHiddenModulesOk() (*[]string, bool)`

GetHiddenModulesOk returns a tuple with the HiddenModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHiddenModules

`func (o *TeamCreateAttributes) SetHiddenModules(v []string)`

SetHiddenModules sets HiddenModules field to given value.

### HasHiddenModules

`func (o *TeamCreateAttributes) HasHiddenModules() bool`

HasHiddenModules returns a boolean if a field has been set.

### GetName

`func (o *TeamCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TeamCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TeamCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetVisibleModules

`func (o *TeamCreateAttributes) GetVisibleModules() []string`

GetVisibleModules returns the VisibleModules field if non-nil, zero value otherwise.

### GetVisibleModulesOk

`func (o *TeamCreateAttributes) GetVisibleModulesOk() (*[]string, bool)`

GetVisibleModulesOk returns a tuple with the VisibleModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibleModules

`func (o *TeamCreateAttributes) SetVisibleModules(v []string)`

SetVisibleModules sets VisibleModules field to given value.

### HasVisibleModules

`func (o *TeamCreateAttributes) HasVisibleModules() bool`

HasVisibleModules returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


