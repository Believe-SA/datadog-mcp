# FindingMute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Additional information about the reason why this finding is muted or unmuted. | [optional] 
**ExpirationDate** | Pointer to **int64** | The expiration date of the mute or unmute action (Unix ms). | [optional] 
**Muted** | Pointer to **bool** | Whether this finding is muted or unmuted. | [optional] 
**Reason** | Pointer to [**FindingMuteReason**](FindingMuteReason.md) |  | [optional] 
**StartDate** | Pointer to **int64** | The start of the mute period. | [optional] 
**Uuid** | Pointer to **string** | The ID of the user who muted or unmuted this finding. | [optional] 

## Methods

### NewFindingMute

`func NewFindingMute() *FindingMute`

NewFindingMute instantiates a new FindingMute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFindingMuteWithDefaults

`func NewFindingMuteWithDefaults() *FindingMute`

NewFindingMuteWithDefaults instantiates a new FindingMute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *FindingMute) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *FindingMute) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *FindingMute) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *FindingMute) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExpirationDate

`func (o *FindingMute) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *FindingMute) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *FindingMute) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *FindingMute) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetMuted

`func (o *FindingMute) GetMuted() bool`

GetMuted returns the Muted field if non-nil, zero value otherwise.

### GetMutedOk

`func (o *FindingMute) GetMutedOk() (*bool, bool)`

GetMutedOk returns a tuple with the Muted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuted

`func (o *FindingMute) SetMuted(v bool)`

SetMuted sets Muted field to given value.

### HasMuted

`func (o *FindingMute) HasMuted() bool`

HasMuted returns a boolean if a field has been set.

### GetReason

`func (o *FindingMute) GetReason() FindingMuteReason`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *FindingMute) GetReasonOk() (*FindingMuteReason, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *FindingMute) SetReason(v FindingMuteReason)`

SetReason sets Reason field to given value.

### HasReason

`func (o *FindingMute) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetStartDate

`func (o *FindingMute) GetStartDate() int64`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *FindingMute) GetStartDateOk() (*int64, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *FindingMute) SetStartDate(v int64)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *FindingMute) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### GetUuid

`func (o *FindingMute) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *FindingMute) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *FindingMute) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *FindingMute) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


