# GCPUsageCostConfigAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | The GCP account ID. | 
**BucketName** | **string** | The GCP bucket name used to store the Usage Cost export. | 
**CreatedAt** | Pointer to **string** | The timestamp when the GCP Usage Cost config was created. | [optional] 
**Dataset** | **string** | The export dataset name used for the GCP Usage Cost Report. | 
**ErrorMessages** | Pointer to **[]string** | The error messages for the GCP Usage Cost config. | [optional] 
**ExportPrefix** | **string** | The export prefix used for the GCP Usage Cost Report. | 
**ExportProjectName** | **string** | The name of the GCP Usage Cost Report. | 
**Months** | Pointer to **int32** | The number of months the report has been backfilled. | [optional] 
**ProjectId** | Pointer to **string** | The &#x60;project_id&#x60; of the GCP Usage Cost report. | [optional] 
**ServiceAccount** | **string** | The unique GCP service account email. | 
**Status** | **string** | The status of the GCP Usage Cost config. | 
**StatusUpdatedAt** | Pointer to **string** | The timestamp when the GCP Usage Cost config status was updated. | [optional] 
**UpdatedAt** | Pointer to **string** | The timestamp when the GCP Usage Cost config status was updated. | [optional] 

## Methods

### NewGCPUsageCostConfigAttributes

`func NewGCPUsageCostConfigAttributes(accountId string, bucketName string, dataset string, exportPrefix string, exportProjectName string, serviceAccount string, status string, ) *GCPUsageCostConfigAttributes`

NewGCPUsageCostConfigAttributes instantiates a new GCPUsageCostConfigAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPUsageCostConfigAttributesWithDefaults

`func NewGCPUsageCostConfigAttributesWithDefaults() *GCPUsageCostConfigAttributes`

NewGCPUsageCostConfigAttributesWithDefaults instantiates a new GCPUsageCostConfigAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *GCPUsageCostConfigAttributes) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *GCPUsageCostConfigAttributes) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *GCPUsageCostConfigAttributes) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetBucketName

`func (o *GCPUsageCostConfigAttributes) GetBucketName() string`

GetBucketName returns the BucketName field if non-nil, zero value otherwise.

### GetBucketNameOk

`func (o *GCPUsageCostConfigAttributes) GetBucketNameOk() (*string, bool)`

GetBucketNameOk returns a tuple with the BucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketName

`func (o *GCPUsageCostConfigAttributes) SetBucketName(v string)`

SetBucketName sets BucketName field to given value.


### GetCreatedAt

`func (o *GCPUsageCostConfigAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GCPUsageCostConfigAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GCPUsageCostConfigAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *GCPUsageCostConfigAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDataset

`func (o *GCPUsageCostConfigAttributes) GetDataset() string`

GetDataset returns the Dataset field if non-nil, zero value otherwise.

### GetDatasetOk

`func (o *GCPUsageCostConfigAttributes) GetDatasetOk() (*string, bool)`

GetDatasetOk returns a tuple with the Dataset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataset

`func (o *GCPUsageCostConfigAttributes) SetDataset(v string)`

SetDataset sets Dataset field to given value.


### GetErrorMessages

`func (o *GCPUsageCostConfigAttributes) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *GCPUsageCostConfigAttributes) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *GCPUsageCostConfigAttributes) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *GCPUsageCostConfigAttributes) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### SetErrorMessagesNil

`func (o *GCPUsageCostConfigAttributes) SetErrorMessagesNil(b bool)`

 SetErrorMessagesNil sets the value for ErrorMessages to be an explicit nil

### UnsetErrorMessages
`func (o *GCPUsageCostConfigAttributes) UnsetErrorMessages()`

UnsetErrorMessages ensures that no value is present for ErrorMessages, not even an explicit nil
### GetExportPrefix

`func (o *GCPUsageCostConfigAttributes) GetExportPrefix() string`

GetExportPrefix returns the ExportPrefix field if non-nil, zero value otherwise.

### GetExportPrefixOk

`func (o *GCPUsageCostConfigAttributes) GetExportPrefixOk() (*string, bool)`

GetExportPrefixOk returns a tuple with the ExportPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportPrefix

`func (o *GCPUsageCostConfigAttributes) SetExportPrefix(v string)`

SetExportPrefix sets ExportPrefix field to given value.


### GetExportProjectName

`func (o *GCPUsageCostConfigAttributes) GetExportProjectName() string`

GetExportProjectName returns the ExportProjectName field if non-nil, zero value otherwise.

### GetExportProjectNameOk

`func (o *GCPUsageCostConfigAttributes) GetExportProjectNameOk() (*string, bool)`

GetExportProjectNameOk returns a tuple with the ExportProjectName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportProjectName

`func (o *GCPUsageCostConfigAttributes) SetExportProjectName(v string)`

SetExportProjectName sets ExportProjectName field to given value.


### GetMonths

`func (o *GCPUsageCostConfigAttributes) GetMonths() int32`

GetMonths returns the Months field if non-nil, zero value otherwise.

### GetMonthsOk

`func (o *GCPUsageCostConfigAttributes) GetMonthsOk() (*int32, bool)`

GetMonthsOk returns a tuple with the Months field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonths

`func (o *GCPUsageCostConfigAttributes) SetMonths(v int32)`

SetMonths sets Months field to given value.

### HasMonths

`func (o *GCPUsageCostConfigAttributes) HasMonths() bool`

HasMonths returns a boolean if a field has been set.

### GetProjectId

`func (o *GCPUsageCostConfigAttributes) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *GCPUsageCostConfigAttributes) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *GCPUsageCostConfigAttributes) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.

### HasProjectId

`func (o *GCPUsageCostConfigAttributes) HasProjectId() bool`

HasProjectId returns a boolean if a field has been set.

### GetServiceAccount

`func (o *GCPUsageCostConfigAttributes) GetServiceAccount() string`

GetServiceAccount returns the ServiceAccount field if non-nil, zero value otherwise.

### GetServiceAccountOk

`func (o *GCPUsageCostConfigAttributes) GetServiceAccountOk() (*string, bool)`

GetServiceAccountOk returns a tuple with the ServiceAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceAccount

`func (o *GCPUsageCostConfigAttributes) SetServiceAccount(v string)`

SetServiceAccount sets ServiceAccount field to given value.


### GetStatus

`func (o *GCPUsageCostConfigAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GCPUsageCostConfigAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GCPUsageCostConfigAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStatusUpdatedAt

`func (o *GCPUsageCostConfigAttributes) GetStatusUpdatedAt() string`

GetStatusUpdatedAt returns the StatusUpdatedAt field if non-nil, zero value otherwise.

### GetStatusUpdatedAtOk

`func (o *GCPUsageCostConfigAttributes) GetStatusUpdatedAtOk() (*string, bool)`

GetStatusUpdatedAtOk returns a tuple with the StatusUpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusUpdatedAt

`func (o *GCPUsageCostConfigAttributes) SetStatusUpdatedAt(v string)`

SetStatusUpdatedAt sets StatusUpdatedAt field to given value.

### HasStatusUpdatedAt

`func (o *GCPUsageCostConfigAttributes) HasStatusUpdatedAt() bool`

HasStatusUpdatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *GCPUsageCostConfigAttributes) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *GCPUsageCostConfigAttributes) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *GCPUsageCostConfigAttributes) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *GCPUsageCostConfigAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


