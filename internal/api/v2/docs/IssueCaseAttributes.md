# IssueCaseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArchivedAt** | Pointer to **time.Time** | Timestamp of when the case was archived. | [optional] 
**ClosedAt** | Pointer to **time.Time** | Timestamp of when the case was closed. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Timestamp of when the case was created. | [optional] 
**CreationSource** | Pointer to **string** | Source of the case creation. | [optional] 
**Description** | Pointer to **string** | Description of the case. | [optional] 
**DueDate** | Pointer to **string** | Due date of the case. | [optional] 
**Insights** | Pointer to [**[]IssueCaseInsight**](IssueCaseInsight.md) | Insights of the case. | [optional] 
**JiraIssue** | Pointer to [**IssueCaseJiraIssue**](IssueCaseJiraIssue.md) |  | [optional] 
**Key** | Pointer to **string** | Key of the case. | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Timestamp of when the case was last modified. | [optional] 
**Priority** | Pointer to [**CasePriority**](CasePriority.md) |  | [optional] [default to NOT_DEFINED]
**Status** | Pointer to [**CaseStatus**](CaseStatus.md) |  | [optional] 
**Title** | Pointer to **string** | Title of the case. | [optional] 
**Type** | Pointer to **string** | Type of the case. | [optional] 

## Methods

### NewIssueCaseAttributes

`func NewIssueCaseAttributes() *IssueCaseAttributes`

NewIssueCaseAttributes instantiates a new IssueCaseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueCaseAttributesWithDefaults

`func NewIssueCaseAttributesWithDefaults() *IssueCaseAttributes`

NewIssueCaseAttributesWithDefaults instantiates a new IssueCaseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArchivedAt

`func (o *IssueCaseAttributes) GetArchivedAt() time.Time`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *IssueCaseAttributes) GetArchivedAtOk() (*time.Time, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *IssueCaseAttributes) SetArchivedAt(v time.Time)`

SetArchivedAt sets ArchivedAt field to given value.

### HasArchivedAt

`func (o *IssueCaseAttributes) HasArchivedAt() bool`

HasArchivedAt returns a boolean if a field has been set.

### GetClosedAt

`func (o *IssueCaseAttributes) GetClosedAt() time.Time`

GetClosedAt returns the ClosedAt field if non-nil, zero value otherwise.

### GetClosedAtOk

`func (o *IssueCaseAttributes) GetClosedAtOk() (*time.Time, bool)`

GetClosedAtOk returns a tuple with the ClosedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosedAt

`func (o *IssueCaseAttributes) SetClosedAt(v time.Time)`

SetClosedAt sets ClosedAt field to given value.

### HasClosedAt

`func (o *IssueCaseAttributes) HasClosedAt() bool`

HasClosedAt returns a boolean if a field has been set.

### GetCreatedAt

`func (o *IssueCaseAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *IssueCaseAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *IssueCaseAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *IssueCaseAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreationSource

`func (o *IssueCaseAttributes) GetCreationSource() string`

GetCreationSource returns the CreationSource field if non-nil, zero value otherwise.

### GetCreationSourceOk

`func (o *IssueCaseAttributes) GetCreationSourceOk() (*string, bool)`

GetCreationSourceOk returns a tuple with the CreationSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreationSource

`func (o *IssueCaseAttributes) SetCreationSource(v string)`

SetCreationSource sets CreationSource field to given value.

### HasCreationSource

`func (o *IssueCaseAttributes) HasCreationSource() bool`

HasCreationSource returns a boolean if a field has been set.

### GetDescription

`func (o *IssueCaseAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IssueCaseAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IssueCaseAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IssueCaseAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDueDate

`func (o *IssueCaseAttributes) GetDueDate() string`

GetDueDate returns the DueDate field if non-nil, zero value otherwise.

### GetDueDateOk

`func (o *IssueCaseAttributes) GetDueDateOk() (*string, bool)`

GetDueDateOk returns a tuple with the DueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueDate

`func (o *IssueCaseAttributes) SetDueDate(v string)`

SetDueDate sets DueDate field to given value.

### HasDueDate

`func (o *IssueCaseAttributes) HasDueDate() bool`

HasDueDate returns a boolean if a field has been set.

### GetInsights

`func (o *IssueCaseAttributes) GetInsights() []IssueCaseInsight`

GetInsights returns the Insights field if non-nil, zero value otherwise.

### GetInsightsOk

`func (o *IssueCaseAttributes) GetInsightsOk() (*[]IssueCaseInsight, bool)`

GetInsightsOk returns a tuple with the Insights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsights

`func (o *IssueCaseAttributes) SetInsights(v []IssueCaseInsight)`

SetInsights sets Insights field to given value.

### HasInsights

`func (o *IssueCaseAttributes) HasInsights() bool`

HasInsights returns a boolean if a field has been set.

### GetJiraIssue

`func (o *IssueCaseAttributes) GetJiraIssue() IssueCaseJiraIssue`

GetJiraIssue returns the JiraIssue field if non-nil, zero value otherwise.

### GetJiraIssueOk

`func (o *IssueCaseAttributes) GetJiraIssueOk() (*IssueCaseJiraIssue, bool)`

GetJiraIssueOk returns a tuple with the JiraIssue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJiraIssue

`func (o *IssueCaseAttributes) SetJiraIssue(v IssueCaseJiraIssue)`

SetJiraIssue sets JiraIssue field to given value.

### HasJiraIssue

`func (o *IssueCaseAttributes) HasJiraIssue() bool`

HasJiraIssue returns a boolean if a field has been set.

### GetKey

`func (o *IssueCaseAttributes) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *IssueCaseAttributes) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *IssueCaseAttributes) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *IssueCaseAttributes) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetModifiedAt

`func (o *IssueCaseAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *IssueCaseAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *IssueCaseAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *IssueCaseAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetPriority

`func (o *IssueCaseAttributes) GetPriority() CasePriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *IssueCaseAttributes) GetPriorityOk() (*CasePriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *IssueCaseAttributes) SetPriority(v CasePriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *IssueCaseAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetStatus

`func (o *IssueCaseAttributes) GetStatus() CaseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *IssueCaseAttributes) GetStatusOk() (*CaseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *IssueCaseAttributes) SetStatus(v CaseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *IssueCaseAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTitle

`func (o *IssueCaseAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *IssueCaseAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *IssueCaseAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *IssueCaseAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *IssueCaseAttributes) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IssueCaseAttributes) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IssueCaseAttributes) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *IssueCaseAttributes) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


