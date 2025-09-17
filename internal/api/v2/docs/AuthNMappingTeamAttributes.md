# AuthNMappingTeamAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Avatar** | Pointer to **NullableString** | Unicode representation of the avatar for the team, limited to a single grapheme | [optional] 
**Banner** | Pointer to **NullableInt64** | Banner selection for the team | [optional] 
**Handle** | Pointer to **string** | The team&#39;s identifier | [optional] 
**LinkCount** | Pointer to **int32** | The number of links belonging to the team | [optional] [readonly] 
**Name** | Pointer to **string** | The name of the team | [optional] 
**Summary** | Pointer to **NullableString** | A brief summary of the team, derived from the &#x60;description&#x60; | [optional] 
**UserCount** | Pointer to **int32** | The number of users belonging to the team | [optional] [readonly] 

## Methods

### NewAuthNMappingTeamAttributes

`func NewAuthNMappingTeamAttributes() *AuthNMappingTeamAttributes`

NewAuthNMappingTeamAttributes instantiates a new AuthNMappingTeamAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthNMappingTeamAttributesWithDefaults

`func NewAuthNMappingTeamAttributesWithDefaults() *AuthNMappingTeamAttributes`

NewAuthNMappingTeamAttributesWithDefaults instantiates a new AuthNMappingTeamAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvatar

`func (o *AuthNMappingTeamAttributes) GetAvatar() string`

GetAvatar returns the Avatar field if non-nil, zero value otherwise.

### GetAvatarOk

`func (o *AuthNMappingTeamAttributes) GetAvatarOk() (*string, bool)`

GetAvatarOk returns a tuple with the Avatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatar

`func (o *AuthNMappingTeamAttributes) SetAvatar(v string)`

SetAvatar sets Avatar field to given value.

### HasAvatar

`func (o *AuthNMappingTeamAttributes) HasAvatar() bool`

HasAvatar returns a boolean if a field has been set.

### SetAvatarNil

`func (o *AuthNMappingTeamAttributes) SetAvatarNil(b bool)`

 SetAvatarNil sets the value for Avatar to be an explicit nil

### UnsetAvatar
`func (o *AuthNMappingTeamAttributes) UnsetAvatar()`

UnsetAvatar ensures that no value is present for Avatar, not even an explicit nil
### GetBanner

`func (o *AuthNMappingTeamAttributes) GetBanner() int64`

GetBanner returns the Banner field if non-nil, zero value otherwise.

### GetBannerOk

`func (o *AuthNMappingTeamAttributes) GetBannerOk() (*int64, bool)`

GetBannerOk returns a tuple with the Banner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBanner

`func (o *AuthNMappingTeamAttributes) SetBanner(v int64)`

SetBanner sets Banner field to given value.

### HasBanner

`func (o *AuthNMappingTeamAttributes) HasBanner() bool`

HasBanner returns a boolean if a field has been set.

### SetBannerNil

`func (o *AuthNMappingTeamAttributes) SetBannerNil(b bool)`

 SetBannerNil sets the value for Banner to be an explicit nil

### UnsetBanner
`func (o *AuthNMappingTeamAttributes) UnsetBanner()`

UnsetBanner ensures that no value is present for Banner, not even an explicit nil
### GetHandle

`func (o *AuthNMappingTeamAttributes) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *AuthNMappingTeamAttributes) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *AuthNMappingTeamAttributes) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *AuthNMappingTeamAttributes) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetLinkCount

`func (o *AuthNMappingTeamAttributes) GetLinkCount() int32`

GetLinkCount returns the LinkCount field if non-nil, zero value otherwise.

### GetLinkCountOk

`func (o *AuthNMappingTeamAttributes) GetLinkCountOk() (*int32, bool)`

GetLinkCountOk returns a tuple with the LinkCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkCount

`func (o *AuthNMappingTeamAttributes) SetLinkCount(v int32)`

SetLinkCount sets LinkCount field to given value.

### HasLinkCount

`func (o *AuthNMappingTeamAttributes) HasLinkCount() bool`

HasLinkCount returns a boolean if a field has been set.

### GetName

`func (o *AuthNMappingTeamAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AuthNMappingTeamAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AuthNMappingTeamAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AuthNMappingTeamAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSummary

`func (o *AuthNMappingTeamAttributes) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *AuthNMappingTeamAttributes) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *AuthNMappingTeamAttributes) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *AuthNMappingTeamAttributes) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### SetSummaryNil

`func (o *AuthNMappingTeamAttributes) SetSummaryNil(b bool)`

 SetSummaryNil sets the value for Summary to be an explicit nil

### UnsetSummary
`func (o *AuthNMappingTeamAttributes) UnsetSummary()`

UnsetSummary ensures that no value is present for Summary, not even an explicit nil
### GetUserCount

`func (o *AuthNMappingTeamAttributes) GetUserCount() int32`

GetUserCount returns the UserCount field if non-nil, zero value otherwise.

### GetUserCountOk

`func (o *AuthNMappingTeamAttributes) GetUserCountOk() (*int32, bool)`

GetUserCountOk returns a tuple with the UserCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserCount

`func (o *AuthNMappingTeamAttributes) SetUserCount(v int32)`

SetUserCount sets UserCount field to given value.

### HasUserCount

`func (o *AuthNMappingTeamAttributes) HasUserCount() bool`

HasUserCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


