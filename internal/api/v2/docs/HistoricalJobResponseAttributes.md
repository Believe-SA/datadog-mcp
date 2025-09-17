# HistoricalJobResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **string** | Time when the job was created. | [optional] 
**CreatedByHandle** | Pointer to **string** | The handle of the user who created the job. | [optional] 
**CreatedByName** | Pointer to **string** | The name of the user who created the job. | [optional] 
**CreatedFromRuleId** | Pointer to **string** | ID of the rule used to create the job (if it is created from a rule). | [optional] 
**JobDefinition** | Pointer to [**JobDefinition**](JobDefinition.md) |  | [optional] 
**JobName** | Pointer to **string** | Job name. | [optional] 
**JobStatus** | Pointer to **string** | Job status. | [optional] 
**ModifiedAt** | Pointer to **string** | Last modification time of the job. | [optional] 

## Methods

### NewHistoricalJobResponseAttributes

`func NewHistoricalJobResponseAttributes() *HistoricalJobResponseAttributes`

NewHistoricalJobResponseAttributes instantiates a new HistoricalJobResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHistoricalJobResponseAttributesWithDefaults

`func NewHistoricalJobResponseAttributesWithDefaults() *HistoricalJobResponseAttributes`

NewHistoricalJobResponseAttributesWithDefaults instantiates a new HistoricalJobResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *HistoricalJobResponseAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HistoricalJobResponseAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HistoricalJobResponseAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HistoricalJobResponseAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedByHandle

`func (o *HistoricalJobResponseAttributes) GetCreatedByHandle() string`

GetCreatedByHandle returns the CreatedByHandle field if non-nil, zero value otherwise.

### GetCreatedByHandleOk

`func (o *HistoricalJobResponseAttributes) GetCreatedByHandleOk() (*string, bool)`

GetCreatedByHandleOk returns a tuple with the CreatedByHandle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByHandle

`func (o *HistoricalJobResponseAttributes) SetCreatedByHandle(v string)`

SetCreatedByHandle sets CreatedByHandle field to given value.

### HasCreatedByHandle

`func (o *HistoricalJobResponseAttributes) HasCreatedByHandle() bool`

HasCreatedByHandle returns a boolean if a field has been set.

### GetCreatedByName

`func (o *HistoricalJobResponseAttributes) GetCreatedByName() string`

GetCreatedByName returns the CreatedByName field if non-nil, zero value otherwise.

### GetCreatedByNameOk

`func (o *HistoricalJobResponseAttributes) GetCreatedByNameOk() (*string, bool)`

GetCreatedByNameOk returns a tuple with the CreatedByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByName

`func (o *HistoricalJobResponseAttributes) SetCreatedByName(v string)`

SetCreatedByName sets CreatedByName field to given value.

### HasCreatedByName

`func (o *HistoricalJobResponseAttributes) HasCreatedByName() bool`

HasCreatedByName returns a boolean if a field has been set.

### GetCreatedFromRuleId

`func (o *HistoricalJobResponseAttributes) GetCreatedFromRuleId() string`

GetCreatedFromRuleId returns the CreatedFromRuleId field if non-nil, zero value otherwise.

### GetCreatedFromRuleIdOk

`func (o *HistoricalJobResponseAttributes) GetCreatedFromRuleIdOk() (*string, bool)`

GetCreatedFromRuleIdOk returns a tuple with the CreatedFromRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromRuleId

`func (o *HistoricalJobResponseAttributes) SetCreatedFromRuleId(v string)`

SetCreatedFromRuleId sets CreatedFromRuleId field to given value.

### HasCreatedFromRuleId

`func (o *HistoricalJobResponseAttributes) HasCreatedFromRuleId() bool`

HasCreatedFromRuleId returns a boolean if a field has been set.

### GetJobDefinition

`func (o *HistoricalJobResponseAttributes) GetJobDefinition() JobDefinition`

GetJobDefinition returns the JobDefinition field if non-nil, zero value otherwise.

### GetJobDefinitionOk

`func (o *HistoricalJobResponseAttributes) GetJobDefinitionOk() (*JobDefinition, bool)`

GetJobDefinitionOk returns a tuple with the JobDefinition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobDefinition

`func (o *HistoricalJobResponseAttributes) SetJobDefinition(v JobDefinition)`

SetJobDefinition sets JobDefinition field to given value.

### HasJobDefinition

`func (o *HistoricalJobResponseAttributes) HasJobDefinition() bool`

HasJobDefinition returns a boolean if a field has been set.

### GetJobName

`func (o *HistoricalJobResponseAttributes) GetJobName() string`

GetJobName returns the JobName field if non-nil, zero value otherwise.

### GetJobNameOk

`func (o *HistoricalJobResponseAttributes) GetJobNameOk() (*string, bool)`

GetJobNameOk returns a tuple with the JobName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobName

`func (o *HistoricalJobResponseAttributes) SetJobName(v string)`

SetJobName sets JobName field to given value.

### HasJobName

`func (o *HistoricalJobResponseAttributes) HasJobName() bool`

HasJobName returns a boolean if a field has been set.

### GetJobStatus

`func (o *HistoricalJobResponseAttributes) GetJobStatus() string`

GetJobStatus returns the JobStatus field if non-nil, zero value otherwise.

### GetJobStatusOk

`func (o *HistoricalJobResponseAttributes) GetJobStatusOk() (*string, bool)`

GetJobStatusOk returns a tuple with the JobStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobStatus

`func (o *HistoricalJobResponseAttributes) SetJobStatus(v string)`

SetJobStatus sets JobStatus field to given value.

### HasJobStatus

`func (o *HistoricalJobResponseAttributes) HasJobStatus() bool`

HasJobStatus returns a boolean if a field has been set.

### GetModifiedAt

`func (o *HistoricalJobResponseAttributes) GetModifiedAt() string`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *HistoricalJobResponseAttributes) GetModifiedAtOk() (*string, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *HistoricalJobResponseAttributes) SetModifiedAt(v string)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *HistoricalJobResponseAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


