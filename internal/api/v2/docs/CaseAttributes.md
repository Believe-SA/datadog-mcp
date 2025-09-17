# CaseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArchivedAt** | Pointer to **NullableTime** | Timestamp of when the case was archived | [optional] [readonly] 
**Attributes** | Pointer to **map[string][]string** | The definition of &#x60;CaseObjectAttributes&#x60; object. | [optional] 
**ClosedAt** | Pointer to **NullableTime** | Timestamp of when the case was closed | [optional] [readonly] 
**CreatedAt** | Pointer to **time.Time** | Timestamp of when the case was created | [optional] [readonly] 
**Description** | Pointer to **string** | Description | [optional] 
**JiraIssue** | Pointer to [**NullableJiraIssue**](JiraIssue.md) |  | [optional] 
**Key** | Pointer to **string** | Key | [optional] 
**ModifiedAt** | Pointer to **NullableTime** | Timestamp of when the case was last modified | [optional] [readonly] 
**Priority** | Pointer to [**CasePriority**](CasePriority.md) |  | [optional] [default to NOT_DEFINED]
**ServiceNowTicket** | Pointer to [**NullableServiceNowTicket**](ServiceNowTicket.md) |  | [optional] 
**Status** | Pointer to [**CaseStatus**](CaseStatus.md) |  | [optional] 
**Title** | Pointer to **string** | Title | [optional] 
**Type** | Pointer to [**CaseType**](CaseType.md) |  | [optional] 

## Methods

### NewCaseAttributes

`func NewCaseAttributes() *CaseAttributes`

NewCaseAttributes instantiates a new CaseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseAttributesWithDefaults

`func NewCaseAttributesWithDefaults() *CaseAttributes`

NewCaseAttributesWithDefaults instantiates a new CaseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArchivedAt

`func (o *CaseAttributes) GetArchivedAt() time.Time`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *CaseAttributes) GetArchivedAtOk() (*time.Time, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *CaseAttributes) SetArchivedAt(v time.Time)`

SetArchivedAt sets ArchivedAt field to given value.

### HasArchivedAt

`func (o *CaseAttributes) HasArchivedAt() bool`

HasArchivedAt returns a boolean if a field has been set.

### SetArchivedAtNil

`func (o *CaseAttributes) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *CaseAttributes) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil
### GetAttributes

`func (o *CaseAttributes) GetAttributes() map[string][]string`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CaseAttributes) GetAttributesOk() (*map[string][]string, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CaseAttributes) SetAttributes(v map[string][]string)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CaseAttributes) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetClosedAt

`func (o *CaseAttributes) GetClosedAt() time.Time`

GetClosedAt returns the ClosedAt field if non-nil, zero value otherwise.

### GetClosedAtOk

`func (o *CaseAttributes) GetClosedAtOk() (*time.Time, bool)`

GetClosedAtOk returns a tuple with the ClosedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedAt

`func (o *CaseAttributes) SetClosedAt(v time.Time)`

SetClosedAt sets ClosedAt field to given value.

### HasClosedAt

`func (o *CaseAttributes) HasClosedAt() bool`

HasClosedAt returns a boolean if a field has been set.

### SetClosedAtNil

`func (o *CaseAttributes) SetClosedAtNil(b bool)`

 SetClosedAtNil sets the value for ClosedAt to be an explicit nil

### UnsetClosedAt
`func (o *CaseAttributes) UnsetClosedAt()`

UnsetClosedAt ensures that no value is present for ClosedAt, not even an explicit nil
### GetCreatedAt

`func (o *CaseAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *CaseAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *CaseAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *CaseAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDescription

`func (o *CaseAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CaseAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CaseAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CaseAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetJiraIssue

`func (o *CaseAttributes) GetJiraIssue() JiraIssue`

GetJiraIssue returns the JiraIssue field if non-nil, zero value otherwise.

### GetJiraIssueOk

`func (o *CaseAttributes) GetJiraIssueOk() (*JiraIssue, bool)`

GetJiraIssueOk returns a tuple with the JiraIssue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJiraIssue

`func (o *CaseAttributes) SetJiraIssue(v JiraIssue)`

SetJiraIssue sets JiraIssue field to given value.

### HasJiraIssue

`func (o *CaseAttributes) HasJiraIssue() bool`

HasJiraIssue returns a boolean if a field has been set.

### SetJiraIssueNil

`func (o *CaseAttributes) SetJiraIssueNil(b bool)`

 SetJiraIssueNil sets the value for JiraIssue to be an explicit nil

### UnsetJiraIssue
`func (o *CaseAttributes) UnsetJiraIssue()`

UnsetJiraIssue ensures that no value is present for JiraIssue, not even an explicit nil
### GetKey

`func (o *CaseAttributes) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *CaseAttributes) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *CaseAttributes) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *CaseAttributes) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetModifiedAt

`func (o *CaseAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *CaseAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *CaseAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *CaseAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### SetModifiedAtNil

`func (o *CaseAttributes) SetModifiedAtNil(b bool)`

 SetModifiedAtNil sets the value for ModifiedAt to be an explicit nil

### UnsetModifiedAt
`func (o *CaseAttributes) UnsetModifiedAt()`

UnsetModifiedAt ensures that no value is present for ModifiedAt, not even an explicit nil
### GetPriority

`func (o *CaseAttributes) GetPriority() CasePriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *CaseAttributes) GetPriorityOk() (*CasePriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *CaseAttributes) SetPriority(v CasePriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *CaseAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetServiceNowTicket

`func (o *CaseAttributes) GetServiceNowTicket() ServiceNowTicket`

GetServiceNowTicket returns the ServiceNowTicket field if non-nil, zero value otherwise.

### GetServiceNowTicketOk

`func (o *CaseAttributes) GetServiceNowTicketOk() (*ServiceNowTicket, bool)`

GetServiceNowTicketOk returns a tuple with the ServiceNowTicket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceNowTicket

`func (o *CaseAttributes) SetServiceNowTicket(v ServiceNowTicket)`

SetServiceNowTicket sets ServiceNowTicket field to given value.

### HasServiceNowTicket

`func (o *CaseAttributes) HasServiceNowTicket() bool`

HasServiceNowTicket returns a boolean if a field has been set.

### SetServiceNowTicketNil

`func (o *CaseAttributes) SetServiceNowTicketNil(b bool)`

 SetServiceNowTicketNil sets the value for ServiceNowTicket to be an explicit nil

### UnsetServiceNowTicket
`func (o *CaseAttributes) UnsetServiceNowTicket()`

UnsetServiceNowTicket ensures that no value is present for ServiceNowTicket, not even an explicit nil
### GetStatus

`func (o *CaseAttributes) GetStatus() CaseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CaseAttributes) GetStatusOk() (*CaseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CaseAttributes) SetStatus(v CaseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CaseAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTitle

`func (o *CaseAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CaseAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CaseAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *CaseAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *CaseAttributes) GetType() CaseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CaseAttributes) GetTypeOk() (*CaseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CaseAttributes) SetType(v CaseType)`

SetType sets Type field to given value.

### HasType

`func (o *CaseAttributes) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


