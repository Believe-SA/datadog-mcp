# BulkMuteFindingsRequestProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Additional information about the reason why those findings are muted or unmuted. This field has a maximum limit of 280 characters. | [optional] 
**ExpirationDate** | Pointer to **int64** | The expiration date of the mute or unmute action (Unix ms). It must be set to a value greater than the current timestamp. If this field is not provided, the finding will be muted or unmuted indefinitely, which is equivalent to setting the expiration date to 9999999999999.  | [optional] 
**Muted** | **bool** | Whether those findings should be muted or unmuted. | 
**Reason** | [**FindingMuteReason**](FindingMuteReason.md) |  | 

## Methods

### NewBulkMuteFindingsRequestProperties

`func NewBulkMuteFindingsRequestProperties(muted bool, reason FindingMuteReason, ) *BulkMuteFindingsRequestProperties`

NewBulkMuteFindingsRequestProperties instantiates a new BulkMuteFindingsRequestProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkMuteFindingsRequestPropertiesWithDefaults

`func NewBulkMuteFindingsRequestPropertiesWithDefaults() *BulkMuteFindingsRequestProperties`

NewBulkMuteFindingsRequestPropertiesWithDefaults instantiates a new BulkMuteFindingsRequestProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *BulkMuteFindingsRequestProperties) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *BulkMuteFindingsRequestProperties) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *BulkMuteFindingsRequestProperties) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *BulkMuteFindingsRequestProperties) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExpirationDate

`func (o *BulkMuteFindingsRequestProperties) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *BulkMuteFindingsRequestProperties) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *BulkMuteFindingsRequestProperties) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *BulkMuteFindingsRequestProperties) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetMuted

`func (o *BulkMuteFindingsRequestProperties) GetMuted() bool`

GetMuted returns the Muted field if non-nil, zero value otherwise.

### GetMutedOk

`func (o *BulkMuteFindingsRequestProperties) GetMutedOk() (*bool, bool)`

GetMutedOk returns a tuple with the Muted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMuted

`func (o *BulkMuteFindingsRequestProperties) SetMuted(v bool)`

SetMuted sets Muted field to given value.


### GetReason

`func (o *BulkMuteFindingsRequestProperties) GetReason() FindingMuteReason`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *BulkMuteFindingsRequestProperties) GetReasonOk() (*FindingMuteReason, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *BulkMuteFindingsRequestProperties) SetReason(v FindingMuteReason)`

SetReason sets Reason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


