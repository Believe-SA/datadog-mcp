# GCPUsageCostConfigPostRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BillingAccountId** | **string** | The GCP account ID. | 
**BucketName** | **string** | The GCP bucket name used to store the Usage Cost export. | 
**ExportDatasetName** | **string** | The export dataset name used for the GCP Usage Cost report. | 
**ExportPrefix** | Pointer to **string** | The export prefix used for the GCP Usage Cost report. | [optional] 
**ExportProjectName** | **string** | The name of the GCP Usage Cost report. | 
**ServiceAccount** | **string** | The unique GCP service account email. | 

## Methods

### NewGCPUsageCostConfigPostRequestAttributes

`func NewGCPUsageCostConfigPostRequestAttributes(billingAccountId string, bucketName string, exportDatasetName string, exportProjectName string, serviceAccount string, ) *GCPUsageCostConfigPostRequestAttributes`

NewGCPUsageCostConfigPostRequestAttributes instantiates a new GCPUsageCostConfigPostRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPUsageCostConfigPostRequestAttributesWithDefaults

`func NewGCPUsageCostConfigPostRequestAttributesWithDefaults() *GCPUsageCostConfigPostRequestAttributes`

NewGCPUsageCostConfigPostRequestAttributesWithDefaults instantiates a new GCPUsageCostConfigPostRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBillingAccountId

`func (o *GCPUsageCostConfigPostRequestAttributes) GetBillingAccountId() string`

GetBillingAccountId returns the BillingAccountId field if non-nil, zero value otherwise.

### GetBillingAccountIdOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetBillingAccountIdOk() (*string, bool)`

GetBillingAccountIdOk returns a tuple with the BillingAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingAccountId

`func (o *GCPUsageCostConfigPostRequestAttributes) SetBillingAccountId(v string)`

SetBillingAccountId sets BillingAccountId field to given value.


### GetBucketName

`func (o *GCPUsageCostConfigPostRequestAttributes) GetBucketName() string`

GetBucketName returns the BucketName field if non-nil, zero value otherwise.

### GetBucketNameOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetBucketNameOk() (*string, bool)`

GetBucketNameOk returns a tuple with the BucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucketName

`func (o *GCPUsageCostConfigPostRequestAttributes) SetBucketName(v string)`

SetBucketName sets BucketName field to given value.


### GetExportDatasetName

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportDatasetName() string`

GetExportDatasetName returns the ExportDatasetName field if non-nil, zero value otherwise.

### GetExportDatasetNameOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportDatasetNameOk() (*string, bool)`

GetExportDatasetNameOk returns a tuple with the ExportDatasetName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportDatasetName

`func (o *GCPUsageCostConfigPostRequestAttributes) SetExportDatasetName(v string)`

SetExportDatasetName sets ExportDatasetName field to given value.


### GetExportPrefix

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportPrefix() string`

GetExportPrefix returns the ExportPrefix field if non-nil, zero value otherwise.

### GetExportPrefixOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportPrefixOk() (*string, bool)`

GetExportPrefixOk returns a tuple with the ExportPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportPrefix

`func (o *GCPUsageCostConfigPostRequestAttributes) SetExportPrefix(v string)`

SetExportPrefix sets ExportPrefix field to given value.

### HasExportPrefix

`func (o *GCPUsageCostConfigPostRequestAttributes) HasExportPrefix() bool`

HasExportPrefix returns a boolean if a field has been set.

### GetExportProjectName

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportProjectName() string`

GetExportProjectName returns the ExportProjectName field if non-nil, zero value otherwise.

### GetExportProjectNameOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetExportProjectNameOk() (*string, bool)`

GetExportProjectNameOk returns a tuple with the ExportProjectName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportProjectName

`func (o *GCPUsageCostConfigPostRequestAttributes) SetExportProjectName(v string)`

SetExportProjectName sets ExportProjectName field to given value.


### GetServiceAccount

`func (o *GCPUsageCostConfigPostRequestAttributes) GetServiceAccount() string`

GetServiceAccount returns the ServiceAccount field if non-nil, zero value otherwise.

### GetServiceAccountOk

`func (o *GCPUsageCostConfigPostRequestAttributes) GetServiceAccountOk() (*string, bool)`

GetServiceAccountOk returns a tuple with the ServiceAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceAccount

`func (o *GCPUsageCostConfigPostRequestAttributes) SetServiceAccount(v string)`

SetServiceAccount sets ServiceAccount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


