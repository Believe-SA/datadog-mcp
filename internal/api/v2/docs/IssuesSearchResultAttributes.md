# IssuesSearchResultAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ImpactedSessions** | Pointer to **int64** | Count of sessions impacted by the issue over the queried time window. | [optional] 
**ImpactedUsers** | Pointer to **int64** | Count of users impacted by the issue over the queried time window. | [optional] 
**TotalCount** | Pointer to **int64** | Total count of errors that match the issue over the queried time window. | [optional] 

## Methods

### NewIssuesSearchResultAttributes

`func NewIssuesSearchResultAttributes() *IssuesSearchResultAttributes`

NewIssuesSearchResultAttributes instantiates a new IssuesSearchResultAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuesSearchResultAttributesWithDefaults

`func NewIssuesSearchResultAttributesWithDefaults() *IssuesSearchResultAttributes`

NewIssuesSearchResultAttributesWithDefaults instantiates a new IssuesSearchResultAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImpactedSessions

`func (o *IssuesSearchResultAttributes) GetImpactedSessions() int64`

GetImpactedSessions returns the ImpactedSessions field if non-nil, zero value otherwise.

### GetImpactedSessionsOk

`func (o *IssuesSearchResultAttributes) GetImpactedSessionsOk() (*int64, bool)`

GetImpactedSessionsOk returns a tuple with the ImpactedSessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedSessions

`func (o *IssuesSearchResultAttributes) SetImpactedSessions(v int64)`

SetImpactedSessions sets ImpactedSessions field to given value.

### HasImpactedSessions

`func (o *IssuesSearchResultAttributes) HasImpactedSessions() bool`

HasImpactedSessions returns a boolean if a field has been set.

### GetImpactedUsers

`func (o *IssuesSearchResultAttributes) GetImpactedUsers() int64`

GetImpactedUsers returns the ImpactedUsers field if non-nil, zero value otherwise.

### GetImpactedUsersOk

`func (o *IssuesSearchResultAttributes) GetImpactedUsersOk() (*int64, bool)`

GetImpactedUsersOk returns a tuple with the ImpactedUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedUsers

`func (o *IssuesSearchResultAttributes) SetImpactedUsers(v int64)`

SetImpactedUsers sets ImpactedUsers field to given value.

### HasImpactedUsers

`func (o *IssuesSearchResultAttributes) HasImpactedUsers() bool`

HasImpactedUsers returns a boolean if a field has been set.

### GetTotalCount

`func (o *IssuesSearchResultAttributes) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *IssuesSearchResultAttributes) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *IssuesSearchResultAttributes) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *IssuesSearchResultAttributes) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


