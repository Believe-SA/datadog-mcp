# TeamUpdateAttributes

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

### NewTeamUpdateAttributes

`func NewTeamUpdateAttributes(handle string, name string, ) *TeamUpdateAttributes`

NewTeamUpdateAttributes instantiates a new TeamUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamUpdateAttributesWithDefaults

`func NewTeamUpdateAttributesWithDefaults() *TeamUpdateAttributes`

NewTeamUpdateAttributesWithDefaults instantiates a new TeamUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvatar

`func (o *TeamUpdateAttributes) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *TeamUpdateAttributes) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *TeamUpdateAttributes) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *TeamUpdateAttributes) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *TeamUpdateAttributes) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *TeamUpdateAttributes) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetBanner

`func (o *TeamUpdateAttributes) GetBanner() int64`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *TeamUpdateAttributes) GetBannerOk() (*int64, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *TeamUpdateAttributes) SetBanner(v int64)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *TeamUpdateAttributes) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### SetBannerNil

`func (o *TeamUpdateAttributes) SetBannerNil(b bool)`

 SetBannerNil sets the value for Banner to be an explicit nil

### UnsetBanner
`func (o *TeamUpdateAttributes) UnsetBanner()`

UnsetBanner ensures that no value is present for Banner, not even an explicit nil
### GetDescription

`func (o *TeamUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TeamUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TeamUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TeamUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetHandle

`func (o *TeamUpdateAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *TeamUpdateAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *TeamUpdateAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.


### GetHiddenModules

`func (o *TeamUpdateAttributes) GetHiddenModules() []string`

GetHiddenModules returns the HiddenModules field if non-nil, zero value otherwise.

### GetHiddenModulesOk

`func (o *TeamUpdateAttributes) GetHiddenModulesOk() (*[]string, bool)`

GetHiddenModulesOk returns a tuple with the HiddenModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHiddenModules

`func (o *TeamUpdateAttributes) SetHiddenModules(v []string)`

SetHiddenModules sets HiddenModules field to given value.

### HasHiddenModules

`func (o *TeamUpdateAttributes) HasHiddenModules() bool`

HasHiddenModules returns a boolean if a field has been set.

### GetName

`func (o *TeamUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TeamUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TeamUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetVisibleModules

`func (o *TeamUpdateAttributes) GetVisibleModules() []string`

GetVisibleModules returns the VisibleModules field if non-nil, zero value otherwise.

### GetVisibleModulesOk

`func (o *TeamUpdateAttributes) GetVisibleModulesOk() (*[]string, bool)`

GetVisibleModulesOk returns a tuple with the VisibleModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibleModules

`func (o *TeamUpdateAttributes) SetVisibleModules(v []string)`

SetVisibleModules sets VisibleModules field to given value.

### HasVisibleModules

`func (o *TeamUpdateAttributes) HasVisibleModules() bool`

HasVisibleModules returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


