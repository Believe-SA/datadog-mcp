# AwsCURConfigPostRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountFilters** | Pointer to [**AccountFilteringConfig**](AccountFilteringConfig.md) |  | [optional] 
**AccountId** | **string** | The AWS account ID. | 
**BucketName** | **string** | The AWS bucket name used to store the Cost and Usage Report. | 
**BucketRegion** | Pointer to **string** | The region the bucket is located in. | [optional] 
**Months** | Pointer to **int32** | The month of the report. | [optional] 
**ReportName** | **string** | The name of the Cost and Usage Report. | 
**ReportPrefix** | **string** | The report prefix used for the Cost and Usage Report. | 

## Methods

### NewAwsCURConfigPostRequestAttributes

`func NewAwsCURConfigPostRequestAttributes(accountId string, bucketName string, reportName string, reportPrefix string, ) *AwsCURConfigPostRequestAttributes`

NewAwsCURConfigPostRequestAttributes instantiates a new AwsCURConfigPostRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsCURConfigPostRequestAttributesWithDefaults

`func NewAwsCURConfigPostRequestAttributesWithDefaults() *AwsCURConfigPostRequestAttributes`

NewAwsCURConfigPostRequestAttributesWithDefaults instantiates a new AwsCURConfigPostRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountFilters

`func (o *AwsCURConfigPostRequestAttributes) GetAccountFilters() AccountFilteringConfig`

GetAccountFilters returns the AccountFilters field if non-nil, zero value otherwise.

### GetAccountFiltersOk

`func (o *AwsCURConfigPostRequestAttributes) GetAccountFiltersOk() (*AccountFilteringConfig, bool)`

GetAccountFiltersOk returns a tuple with the AccountFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountFilters

`func (o *AwsCURConfigPostRequestAttributes) SetAccountFilters(v AccountFilteringConfig)`

SetAccountFilters sets AccountFilters field to given value.

### HasAccountFilters

`func (o *AwsCURConfigPostRequestAttributes) HasAccountFilters() bool`

HasAccountFilters returns a boolean if a field has been set.

### GetAccountId

`func (o *AwsCURConfigPostRequestAttributes) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *AwsCURConfigPostRequestAttributes) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *AwsCURConfigPostRequestAttributes) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.


### GetBucketName

`func (o *AwsCURConfigPostRequestAttributes) GetBucketName() string`

GetBucketName returns the BucketName field if non-nil, zero value otherwise.

### GetBucketNameOk

`func (o *AwsCURConfigPostRequestAttributes) GetBucketNameOk() (*string, bool)`

GetBucketNameOk returns a tuple with the BucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketName

`func (o *AwsCURConfigPostRequestAttributes) SetBucketName(v string)`

SetBucketName sets BucketName field to given value.


### GetBucketRegion

`func (o *AwsCURConfigPostRequestAttributes) GetBucketRegion() string`

GetBucketRegion returns the BucketRegion field if non-nil, zero value otherwise.

### GetBucketRegionOk

`func (o *AwsCURConfigPostRequestAttributes) GetBucketRegionOk() (*string, bool)`

GetBucketRegionOk returns a tuple with the BucketRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketRegion

`func (o *AwsCURConfigPostRequestAttributes) SetBucketRegion(v string)`

SetBucketRegion sets BucketRegion field to given value.

### HasBucketRegion

`func (o *AwsCURConfigPostRequestAttributes) HasBucketRegion() bool`

HasBucketRegion returns a boolean if a field has been set.

### GetMonths

`func (o *AwsCURConfigPostRequestAttributes) GetMonths() int32`

GetMonths returns the Months field if non-nil, zero value otherwise.

### GetMonthsOk

`func (o *AwsCURConfigPostRequestAttributes) GetMonthsOk() (*int32, bool)`

GetMonthsOk returns a tuple with the Months field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonths

`func (o *AwsCURConfigPostRequestAttributes) SetMonths(v int32)`

SetMonths sets Months field to given value.

### HasMonths

`func (o *AwsCURConfigPostRequestAttributes) HasMonths() bool`

HasMonths returns a boolean if a field has been set.

### GetReportName

`func (o *AwsCURConfigPostRequestAttributes) GetReportName() string`

GetReportName returns the ReportName field if non-nil, zero value otherwise.

### GetReportNameOk

`func (o *AwsCURConfigPostRequestAttributes) GetReportNameOk() (*string, bool)`

GetReportNameOk returns a tuple with the ReportName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportName

`func (o *AwsCURConfigPostRequestAttributes) SetReportName(v string)`

SetReportName sets ReportName field to given value.


### GetReportPrefix

`func (o *AwsCURConfigPostRequestAttributes) GetReportPrefix() string`

GetReportPrefix returns the ReportPrefix field if non-nil, zero value otherwise.

### GetReportPrefixOk

`func (o *AwsCURConfigPostRequestAttributes) GetReportPrefixOk() (*string, bool)`

GetReportPrefixOk returns a tuple with the ReportPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportPrefix

`func (o *AwsCURConfigPostRequestAttributes) SetReportPrefix(v string)`

SetReportPrefix sets ReportPrefix field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


