# TeamAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Avatar** | Pointer to **NullableString** | Unicode representation of the avatar for the team, limited to a single grapheme | [optional] 
**Banner** | Pointer to **NullableInt64** | Banner selection for the team | [optional] 
**CreatedAt** | Pointer to **time.Time** | Creation date of the team | [optional] 
**Description** | Pointer to **NullableString** | Free-form markdown description/content for the team&#39;s homepage | [optional] 
**Handle** | **string** | The team&#39;s identifier | 
**HiddenModules** | Pointer to **[]string** | Collection of hidden modules for the team | [optional] 
**LinkCount** | Pointer to **int32** | The number of links belonging to the team | [optional] [readonly] 
**ModifiedAt** | Pointer to **time.Time** | Modification date of the team | [optional] 
**Name** | **string** | The name of the team | 
**Summary** | Pointer to **NullableString** | A brief summary of the team, derived from the &#x60;description&#x60; | [optional] 
**UserCount** | Pointer to **int32** | The number of users belonging to the team | [optional] [readonly] 
**VisibleModules** | Pointer to **[]string** | Collection of visible modules for the team | [optional] 

## Methods

### NewTeamAttributes

`func NewTeamAttributes(handle string, name string, ) *TeamAttributes`

NewTeamAttributes instantiates a new TeamAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamAttributesWithDefaults

`func NewTeamAttributesWithDefaults() *TeamAttributes`

NewTeamAttributesWithDefaults instantiates a new TeamAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvatar

`func (o *TeamAttributes) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *TeamAttributes) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *TeamAttributes) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *TeamAttributes) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *TeamAttributes) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *TeamAttributes) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetBanner

`func (o *TeamAttributes) GetBanner() int64`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *TeamAttributes) GetBannerOk() (*int64, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *TeamAttributes) SetBanner(v int64)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *TeamAttributes) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### SetBannerNil

`func (o *TeamAttributes) SetBannerNil(b bool)`

 SetBannerNil sets the value for Banner to be an explicit nil

### UnsetBanner
`func (o *TeamAttributes) UnsetBanner()`

UnsetBanner ensures that no value is present for Banner, not even an explicit nil
### GetCreatedAt

`func (o *TeamAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *TeamAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *TeamAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *TeamAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDescription

`func (o *TeamAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TeamAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TeamAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TeamAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *TeamAttributes) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *TeamAttributes) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetHandle

`func (o *TeamAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *TeamAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *TeamAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.


### GetHiddenModules

`func (o *TeamAttributes) GetHiddenModules() []string`

GetHiddenModules returns the HiddenModules field if non-nil, zero value otherwise.

### GetHiddenModulesOk

`func (o *TeamAttributes) GetHiddenModulesOk() (*[]string, bool)`

GetHiddenModulesOk returns a tuple with the HiddenModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHiddenModules

`func (o *TeamAttributes) SetHiddenModules(v []string)`

SetHiddenModules sets HiddenModules field to given value.

### HasHiddenModules

`func (o *TeamAttributes) HasHiddenModules() bool`

HasHiddenModules returns a boolean if a field has been set.

### GetLinkCount

`func (o *TeamAttributes) GetLinkCount() int32`

GetLinkCount returns the LinkCount field if non-nil, zero value otherwise.

### GetLinkCountOk

`func (o *TeamAttributes) GetLinkCountOk() (*int32, bool)`

GetLinkCountOk returns a tuple with the LinkCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkCount

`func (o *TeamAttributes) SetLinkCount(v int32)`

SetLinkCount sets LinkCount field to given value.

### HasLinkCount

`func (o *TeamAttributes) HasLinkCount() bool`

HasLinkCount returns a boolean if a field has been set.

### GetModifiedAt

`func (o *TeamAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *TeamAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *TeamAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *TeamAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetName

`func (o *TeamAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TeamAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TeamAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetSummary

`func (o *TeamAttributes) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *TeamAttributes) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *TeamAttributes) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *TeamAttributes) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### SetSummaryNil

`func (o *TeamAttributes) SetSummaryNil(b bool)`

 SetSummaryNil sets the value for Summary to be an explicit nil

### UnsetSummary
`func (o *TeamAttributes) UnsetSummary()`

UnsetSummary ensures that no value is present for Summary, not even an explicit nil
### GetUserCount

`func (o *TeamAttributes) GetUserCount() int32`

GetUserCount returns the UserCount field if non-nil, zero value otherwise.

### GetUserCountOk

`func (o *TeamAttributes) GetUserCountOk() (*int32, bool)`

GetUserCountOk returns a tuple with the UserCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserCount

`func (o *TeamAttributes) SetUserCount(v int32)`

SetUserCount sets UserCount field to given value.

### HasUserCount

`func (o *TeamAttributes) HasUserCount() bool`

HasUserCount returns a boolean if a field has been set.

### GetVisibleModules

`func (o *TeamAttributes) GetVisibleModules() []string`

GetVisibleModules returns the VisibleModules field if non-nil, zero value otherwise.

### GetVisibleModulesOk

`func (o *TeamAttributes) GetVisibleModulesOk() (*[]string, bool)`

GetVisibleModulesOk returns a tuple with the VisibleModules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibleModules

`func (o *TeamAttributes) SetVisibleModules(v []string)`

SetVisibleModules sets VisibleModules field to given value.

### HasVisibleModules

`func (o *TeamAttributes) HasVisibleModules() bool`

HasVisibleModules returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


