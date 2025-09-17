# SecurityMonitoringSignalStateUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArchiveComment** | Pointer to **string** | Optional comment to display on archived signals. | [optional] 
**ArchiveReason** | Pointer to [**SecurityMonitoringSignalArchiveReason**](SecurityMonitoringSignalArchiveReason.md) |  | [optional] 
**State** | [**SecurityMonitoringSignalState**](SecurityMonitoringSignalState.md) |  | 
**Version** | Pointer to **int64** | Version of the updated signal. If server side version is higher, update will be rejected. | [optional] 

## Methods

### NewSecurityMonitoringSignalStateUpdateAttributes

`func NewSecurityMonitoringSignalStateUpdateAttributes(state SecurityMonitoringSignalState, ) *SecurityMonitoringSignalStateUpdateAttributes`

NewSecurityMonitoringSignalStateUpdateAttributes instantiates a new SecurityMonitoringSignalStateUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalStateUpdateAttributesWithDefaults

`func NewSecurityMonitoringSignalStateUpdateAttributesWithDefaults() *SecurityMonitoringSignalStateUpdateAttributes`

NewSecurityMonitoringSignalStateUpdateAttributesWithDefaults instantiates a new SecurityMonitoringSignalStateUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArchiveComment

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetArchiveComment() string`

GetArchiveComment returns the ArchiveComment field if non-nil, zero value otherwise.

### GetArchiveCommentOk

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetArchiveCommentOk() (*string, bool)`

GetArchiveCommentOk returns a tuple with the ArchiveComment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveComment

`func (o *SecurityMonitoringSignalStateUpdateAttributes) SetArchiveComment(v string)`

SetArchiveComment sets ArchiveComment field to given value.

### HasArchiveComment

`func (o *SecurityMonitoringSignalStateUpdateAttributes) HasArchiveComment() bool`

HasArchiveComment returns a boolean if a field has been set.

### GetArchiveReason

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetArchiveReason() SecurityMonitoringSignalArchiveReason`

GetArchiveReason returns the ArchiveReason field if non-nil, zero value otherwise.

### GetArchiveReasonOk

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetArchiveReasonOk() (*SecurityMonitoringSignalArchiveReason, bool)`

GetArchiveReasonOk returns a tuple with the ArchiveReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveReason

`func (o *SecurityMonitoringSignalStateUpdateAttributes) SetArchiveReason(v SecurityMonitoringSignalArchiveReason)`

SetArchiveReason sets ArchiveReason field to given value.

### HasArchiveReason

`func (o *SecurityMonitoringSignalStateUpdateAttributes) HasArchiveReason() bool`

HasArchiveReason returns a boolean if a field has been set.

### GetState

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetState() SecurityMonitoringSignalState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetStateOk() (*SecurityMonitoringSignalState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SecurityMonitoringSignalStateUpdateAttributes) SetState(v SecurityMonitoringSignalState)`

SetState sets State field to given value.


### GetVersion

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SecurityMonitoringSignalStateUpdateAttributes) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SecurityMonitoringSignalStateUpdateAttributes) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SecurityMonitoringSignalStateUpdateAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


