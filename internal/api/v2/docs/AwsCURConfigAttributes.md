# AwsCURConfigAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountFilters** | Pointer to [**AccountFilteringConfig**](AccountFilteringConfig.md) |  | [optional] 
**AccountId** | **string** | The AWS account ID. | 
**BucketName** | **string** | The AWS bucket name used to store the Cost and Usage Report. | 
**BucketRegion** | **string** | The region the bucket is located in. | 
**CreatedAt** | Pointer to **string** | The timestamp when the AWS CUR config was created. | [optional] 
**ErrorMessages** | Pointer to **[]string** | The error messages for the AWS CUR config. | [optional] 
**Months** | Pointer to **int32** | The number of months the report has been backfilled. | [optional] 
**ReportName** | **string** | The name of the Cost and Usage Report. | 
**ReportPrefix** | **string** | The report prefix used for the Cost and Usage Report. | 
**Status** | **string** | The status of the AWS CUR. | 
**StatusUpdatedAt** | Pointer to **string** | The timestamp when the AWS CUR config status was updated. | [optional] 
**UpdatedAt** | Pointer to **string** | The timestamp when the AWS CUR config status was updated. | [optional] 

## Methods

### NewAwsCURConfigAttributes

`func NewAwsCURConfigAttributes(accountId string, bucketName string, bucketRegion string, reportName string, reportPrefix string, status string, ) *AwsCURConfigAttributes`

NewAwsCURConfigAttributes instantiates a new AwsCURConfigAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsCURConfigAttributesWithDefaults

`func NewAwsCURConfigAttributesWithDefaults() *AwsCURConfigAttributes`

NewAwsCURConfigAttributesWithDefaults instantiates a new AwsCURConfigAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountFilters

`func (o *AwsCURConfigAttributes) GetAccountFilters() AccountFilteringConfig`

GetAccountFilters returns the AccountFilters field if non-nil, zero value otherwise.

### GetAccountFiltersOk

`func (o *AwsCURConfigAttributes) GetAccountFiltersOk() (*AccountFilteringConfig, bool)`

GetAccountFiltersOk returns a tuple with the AccountFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountFilters

`func (o *AwsCURConfigAttributes) SetAccountFilters(v AccountFilteringConfig)`

SetAccountFilters sets AccountFilters field to given value.

### HasAccountFilters

`func (o *AwsCURConfigAttributes) HasAccountFilters() bool`

HasAccountFilters returns a boolean if a field has been set.

### GetAccountId

`func (o *AwsCURConfigAttributes) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AwsCURConfigAttributes) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AwsCURConfigAttributes) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetBucketName

`func (o *AwsCURConfigAttributes) GetBucketName() string`

GetBucketName returns the BucketName field if non-nil, zero value otherwise.

### GetBucketNameOk

`func (o *AwsCURConfigAttributes) GetBucketNameOk() (*string, bool)`

GetBucketNameOk returns a tuple with the BucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketName

`func (o *AwsCURConfigAttributes) SetBucketName(v string)`

SetBucketName sets BucketName field to given value.


### GetBucketRegion

`func (o *AwsCURConfigAttributes) GetBucketRegion() string`

GetBucketRegion returns the BucketRegion field if non-nil, zero value otherwise.

### GetBucketRegionOk

`func (o *AwsCURConfigAttributes) GetBucketRegionOk() (*string, bool)`

GetBucketRegionOk returns a tuple with the BucketRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketRegion

`func (o *AwsCURConfigAttributes) SetBucketRegion(v string)`

SetBucketRegion sets BucketRegion field to given value.


### GetCreatedAt

`func (o *AwsCURConfigAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *AwsCURConfigAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *AwsCURConfigAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *AwsCURConfigAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetErrorMessages

`func (o *AwsCURConfigAttributes) GetErrorMessages() []string`

GetErrorMessages returns the ErrorMessages field if non-nil, zero value otherwise.

### GetErrorMessagesOk

`func (o *AwsCURConfigAttributes) GetErrorMessagesOk() (*[]string, bool)`

GetErrorMessagesOk returns a tuple with the ErrorMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessages

`func (o *AwsCURConfigAttributes) SetErrorMessages(v []string)`

SetErrorMessages sets ErrorMessages field to given value.

### HasErrorMessages

`func (o *AwsCURConfigAttributes) HasErrorMessages() bool`

HasErrorMessages returns a boolean if a field has been set.

### GetMonths

`func (o *AwsCURConfigAttributes) GetMonths() int32`

GetMonths returns the Months field if non-nil, zero value otherwise.

### GetMonthsOk

`func (o *AwsCURConfigAttributes) GetMonthsOk() (*int32, bool)`

GetMonthsOk returns a tuple with the Months field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonths

`func (o *AwsCURConfigAttributes) SetMonths(v int32)`

SetMonths sets Months field to given value.

### HasMonths

`func (o *AwsCURConfigAttributes) HasMonths() bool`

HasMonths returns a boolean if a field has been set.

### GetReportName

`func (o *AwsCURConfigAttributes) GetReportName() string`

GetReportName returns the ReportName field if non-nil, zero value otherwise.

### GetReportNameOk

`func (o *AwsCURConfigAttributes) GetReportNameOk() (*string, bool)`

GetReportNameOk returns a tuple with the ReportName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportName

`func (o *AwsCURConfigAttributes) SetReportName(v string)`

SetReportName sets ReportName field to given value.


### GetReportPrefix

`func (o *AwsCURConfigAttributes) GetReportPrefix() string`

GetReportPrefix returns the ReportPrefix field if non-nil, zero value otherwise.

### GetReportPrefixOk

`func (o *AwsCURConfigAttributes) GetReportPrefixOk() (*string, bool)`

GetReportPrefixOk returns a tuple with the ReportPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportPrefix

`func (o *AwsCURConfigAttributes) SetReportPrefix(v string)`

SetReportPrefix sets ReportPrefix field to given value.


### GetStatus

`func (o *AwsCURConfigAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AwsCURConfigAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AwsCURConfigAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStatusUpdatedAt

`func (o *AwsCURConfigAttributes) GetStatusUpdatedAt() string`

GetStatusUpdatedAt returns the StatusUpdatedAt field if non-nil, zero value otherwise.

### GetStatusUpdatedAtOk

`func (o *AwsCURConfigAttributes) GetStatusUpdatedAtOk() (*string, bool)`

GetStatusUpdatedAtOk returns a tuple with the StatusUpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusUpdatedAt

`func (o *AwsCURConfigAttributes) SetStatusUpdatedAt(v string)`

SetStatusUpdatedAt sets StatusUpdatedAt field to given value.

### HasStatusUpdatedAt

`func (o *AwsCURConfigAttributes) HasStatusUpdatedAt() bool`

HasStatusUpdatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *AwsCURConfigAttributes) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *AwsCURConfigAttributes) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *AwsCURConfigAttributes) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *AwsCURConfigAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


