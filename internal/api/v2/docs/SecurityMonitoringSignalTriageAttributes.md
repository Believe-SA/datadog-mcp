# SecurityMonitoringSignalTriageAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArchiveComment** | Pointer to **string** | Optional comment to display on archived signals. | [optional] 
**ArchiveCommentTimestamp** | Pointer to **int64** | Timestamp of the last edit to the comment. | [optional] 
**ArchiveCommentUser** | Pointer to [**SecurityMonitoringTriageUser**](SecurityMonitoringTriageUser.md) |  | [optional] 
**ArchiveReason** | Pointer to [**SecurityMonitoringSignalArchiveReason**](SecurityMonitoringSignalArchiveReason.md) |  | [optional] 
**Assignee** | [**SecurityMonitoringTriageUser**](SecurityMonitoringTriageUser.md) |  | 
**IncidentIds** | **[]int64** | Array of incidents that are associated with this signal. | 
**State** | [**SecurityMonitoringSignalState**](SecurityMonitoringSignalState.md) |  | 
**StateUpdateTimestamp** | Pointer to **int64** | Timestamp of the last update to the signal state. | [optional] 
**StateUpdateUser** | Pointer to [**SecurityMonitoringTriageUser**](SecurityMonitoringTriageUser.md) |  | [optional] 

## Methods

### NewSecurityMonitoringSignalTriageAttributes

`func NewSecurityMonitoringSignalTriageAttributes(assignee SecurityMonitoringTriageUser, incidentIds []int64, state SecurityMonitoringSignalState, ) *SecurityMonitoringSignalTriageAttributes`

NewSecurityMonitoringSignalTriageAttributes instantiates a new SecurityMonitoringSignalTriageAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalTriageAttributesWithDefaults

`func NewSecurityMonitoringSignalTriageAttributesWithDefaults() *SecurityMonitoringSignalTriageAttributes`

NewSecurityMonitoringSignalTriageAttributesWithDefaults instantiates a new SecurityMonitoringSignalTriageAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArchiveComment

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveComment() string`

GetArchiveComment returns the ArchiveComment field if non-nil, zero value otherwise.

### GetArchiveCommentOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveCommentOk() (*string, bool)`

GetArchiveCommentOk returns a tuple with the ArchiveComment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveComment

`func (o *SecurityMonitoringSignalTriageAttributes) SetArchiveComment(v string)`

SetArchiveComment sets ArchiveComment field to given value.

### HasArchiveComment

`func (o *SecurityMonitoringSignalTriageAttributes) HasArchiveComment() bool`

HasArchiveComment returns a boolean if a field has been set.

### GetArchiveCommentTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveCommentTimestamp() int64`

GetArchiveCommentTimestamp returns the ArchiveCommentTimestamp field if non-nil, zero value otherwise.

### GetArchiveCommentTimestampOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveCommentTimestampOk() (*int64, bool)`

GetArchiveCommentTimestampOk returns a tuple with the ArchiveCommentTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveCommentTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) SetArchiveCommentTimestamp(v int64)`

SetArchiveCommentTimestamp sets ArchiveCommentTimestamp field to given value.

### HasArchiveCommentTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) HasArchiveCommentTimestamp() bool`

HasArchiveCommentTimestamp returns a boolean if a field has been set.

### GetArchiveCommentUser

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveCommentUser() SecurityMonitoringTriageUser`

GetArchiveCommentUser returns the ArchiveCommentUser field if non-nil, zero value otherwise.

### GetArchiveCommentUserOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveCommentUserOk() (*SecurityMonitoringTriageUser, bool)`

GetArchiveCommentUserOk returns a tuple with the ArchiveCommentUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveCommentUser

`func (o *SecurityMonitoringSignalTriageAttributes) SetArchiveCommentUser(v SecurityMonitoringTriageUser)`

SetArchiveCommentUser sets ArchiveCommentUser field to given value.

### HasArchiveCommentUser

`func (o *SecurityMonitoringSignalTriageAttributes) HasArchiveCommentUser() bool`

HasArchiveCommentUser returns a boolean if a field has been set.

### GetArchiveReason

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveReason() SecurityMonitoringSignalArchiveReason`

GetArchiveReason returns the ArchiveReason field if non-nil, zero value otherwise.

### GetArchiveReasonOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetArchiveReasonOk() (*SecurityMonitoringSignalArchiveReason, bool)`

GetArchiveReasonOk returns a tuple with the ArchiveReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchiveReason

`func (o *SecurityMonitoringSignalTriageAttributes) SetArchiveReason(v SecurityMonitoringSignalArchiveReason)`

SetArchiveReason sets ArchiveReason field to given value.

### HasArchiveReason

`func (o *SecurityMonitoringSignalTriageAttributes) HasArchiveReason() bool`

HasArchiveReason returns a boolean if a field has been set.

### GetAssignee

`func (o *SecurityMonitoringSignalTriageAttributes) GetAssignee() SecurityMonitoringTriageUser`

GetAssignee returns the Assignee field if non-nil, zero value otherwise.

### GetAssigneeOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetAssigneeOk() (*SecurityMonitoringTriageUser, bool)`

GetAssigneeOk returns a tuple with the Assignee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignee

`func (o *SecurityMonitoringSignalTriageAttributes) SetAssignee(v SecurityMonitoringTriageUser)`

SetAssignee sets Assignee field to given value.


### GetIncidentIds

`func (o *SecurityMonitoringSignalTriageAttributes) GetIncidentIds() []int64`

GetIncidentIds returns the IncidentIds field if non-nil, zero value otherwise.

### GetIncidentIdsOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetIncidentIdsOk() (*[]int64, bool)`

GetIncidentIdsOk returns a tuple with the IncidentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidentIds

`func (o *SecurityMonitoringSignalTriageAttributes) SetIncidentIds(v []int64)`

SetIncidentIds sets IncidentIds field to given value.


### GetState

`func (o *SecurityMonitoringSignalTriageAttributes) GetState() SecurityMonitoringSignalState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetStateOk() (*SecurityMonitoringSignalState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SecurityMonitoringSignalTriageAttributes) SetState(v SecurityMonitoringSignalState)`

SetState sets State field to given value.


### GetStateUpdateTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) GetStateUpdateTimestamp() int64`

GetStateUpdateTimestamp returns the StateUpdateTimestamp field if non-nil, zero value otherwise.

### GetStateUpdateTimestampOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetStateUpdateTimestampOk() (*int64, bool)`

GetStateUpdateTimestampOk returns a tuple with the StateUpdateTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateUpdateTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) SetStateUpdateTimestamp(v int64)`

SetStateUpdateTimestamp sets StateUpdateTimestamp field to given value.

### HasStateUpdateTimestamp

`func (o *SecurityMonitoringSignalTriageAttributes) HasStateUpdateTimestamp() bool`

HasStateUpdateTimestamp returns a boolean if a field has been set.

### GetStateUpdateUser

`func (o *SecurityMonitoringSignalTriageAttributes) GetStateUpdateUser() SecurityMonitoringTriageUser`

GetStateUpdateUser returns the StateUpdateUser field if non-nil, zero value otherwise.

### GetStateUpdateUserOk

`func (o *SecurityMonitoringSignalTriageAttributes) GetStateUpdateUserOk() (*SecurityMonitoringTriageUser, bool)`

GetStateUpdateUserOk returns a tuple with the StateUpdateUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateUpdateUser

`func (o *SecurityMonitoringSignalTriageAttributes) SetStateUpdateUser(v SecurityMonitoringTriageUser)`

SetStateUpdateUser sets StateUpdateUser field to given value.

### HasStateUpdateUser

`func (o *SecurityMonitoringSignalTriageAttributes) HasStateUpdateUser() bool`

HasStateUpdateUser returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


