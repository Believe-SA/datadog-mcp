# AWSAccountResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountTags** | Pointer to **[]string** | Tags to apply to all hosts and metrics reporting for this account. Defaults to &#x60;[]&#x60;. | [optional] 
**AuthConfig** | Pointer to [**AWSAuthConfig**](AWSAuthConfig.md) |  | [optional] 
**AwsAccountId** | **string** | AWS Account ID. | 
**AwsPartition** | Pointer to [**AWSAccountPartition**](AWSAccountPartition.md) |  | [optional] 
**AwsRegions** | Pointer to [**AWSRegions**](AWSRegions.md) |  | [optional] 
**CreatedAt** | Pointer to **time.Time** | Timestamp of when the account integration was created. | [optional] [readonly] 
**LogsConfig** | Pointer to [**AWSLogsConfig**](AWSLogsConfig.md) |  | [optional] 
**MetricsConfig** | Pointer to [**AWSMetricsConfig**](AWSMetricsConfig.md) |  | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Timestamp of when the account integration was updated. | [optional] [readonly] 
**ResourcesConfig** | Pointer to [**AWSResourcesConfig**](AWSResourcesConfig.md) |  | [optional] 
**TracesConfig** | Pointer to [**AWSTracesConfig**](AWSTracesConfig.md) |  | [optional] 

## Methods

### NewAWSAccountResponseAttributes

`func NewAWSAccountResponseAttributes(awsAccountId string, ) *AWSAccountResponseAttributes`

NewAWSAccountResponseAttributes instantiates a new AWSAccountResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountResponseAttributesWithDefaults

`func NewAWSAccountResponseAttributesWithDefaults() *AWSAccountResponseAttributes`

NewAWSAccountResponseAttributesWithDefaults instantiates a new AWSAccountResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountTags

`func (o *AWSAccountResponseAttributes) GetAccountTags() []string`

GetAccountTags returns the AccountTags field if non-nil, zero value otherwise.

### GetAccountTagsOk

`func (o *AWSAccountResponseAttributes) GetAccountTagsOk() (*[]string, bool)`

GetAccountTagsOk returns a tuple with the AccountTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountTags

`func (o *AWSAccountResponseAttributes) SetAccountTags(v []string)`

SetAccountTags sets AccountTags field to given value.

### HasAccountTags

`func (o *AWSAccountResponseAttributes) HasAccountTags() bool`

HasAccountTags returns a boolean if a field has been set.

### SetAccountTagsNil

`func (o *AWSAccountResponseAttributes) SetAccountTagsNil(b bool)`

 SetAccountTagsNil sets the value for AccountTags to be an explicit nil

### UnsetAccountTags
`func (o *AWSAccountResponseAttributes) UnsetAccountTags()`

UnsetAccountTags ensures that no value is present for AccountTags, not even an explicit nil
### GetAuthConfig

`func (o *AWSAccountResponseAttributes) GetAuthConfig() AWSAuthConfig`

GetAuthConfig returns the AuthConfig field if non-nil, zero value otherwise.

### GetAuthConfigOk

`func (o *AWSAccountResponseAttributes) GetAuthConfigOk() (*AWSAuthConfig, bool)`

GetAuthConfigOk returns a tuple with the AuthConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthConfig

`func (o *AWSAccountResponseAttributes) SetAuthConfig(v AWSAuthConfig)`

SetAuthConfig sets AuthConfig field to given value.

### HasAuthConfig

`func (o *AWSAccountResponseAttributes) HasAuthConfig() bool`

HasAuthConfig returns a boolean if a field has been set.

### GetAwsAccountId

`func (o *AWSAccountResponseAttributes) GetAwsAccountId() string`

GetAwsAccountId returns the AwsAccountId field if non-nil, zero value otherwise.

### GetAwsAccountIdOk

`func (o *AWSAccountResponseAttributes) GetAwsAccountIdOk() (*string, bool)`

GetAwsAccountIdOk returns a tuple with the AwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAccountId

`func (o *AWSAccountResponseAttributes) SetAwsAccountId(v string)`

SetAwsAccountId sets AwsAccountId field to given value.


### GetAwsPartition

`func (o *AWSAccountResponseAttributes) GetAwsPartition() AWSAccountPartition`

GetAwsPartition returns the AwsPartition field if non-nil, zero value otherwise.

### GetAwsPartitionOk

`func (o *AWSAccountResponseAttributes) GetAwsPartitionOk() (*AWSAccountPartition, bool)`

GetAwsPartitionOk returns a tuple with the AwsPartition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsPartition

`func (o *AWSAccountResponseAttributes) SetAwsPartition(v AWSAccountPartition)`

SetAwsPartition sets AwsPartition field to given value.

### HasAwsPartition

`func (o *AWSAccountResponseAttributes) HasAwsPartition() bool`

HasAwsPartition returns a boolean if a field has been set.

### GetAwsRegions

`func (o *AWSAccountResponseAttributes) GetAwsRegions() AWSRegions`

GetAwsRegions returns the AwsRegions field if non-nil, zero value otherwise.

### GetAwsRegionsOk

`func (o *AWSAccountResponseAttributes) GetAwsRegionsOk() (*AWSRegions, bool)`

GetAwsRegionsOk returns a tuple with the AwsRegions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRegions

`func (o *AWSAccountResponseAttributes) SetAwsRegions(v AWSRegions)`

SetAwsRegions sets AwsRegions field to given value.

### HasAwsRegions

`func (o *AWSAccountResponseAttributes) HasAwsRegions() bool`

HasAwsRegions returns a boolean if a field has been set.

### GetCreatedAt

`func (o *AWSAccountResponseAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *AWSAccountResponseAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *AWSAccountResponseAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *AWSAccountResponseAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetLogsConfig

`func (o *AWSAccountResponseAttributes) GetLogsConfig() AWSLogsConfig`

GetLogsConfig returns the LogsConfig field if non-nil, zero value otherwise.

### GetLogsConfigOk

`func (o *AWSAccountResponseAttributes) GetLogsConfigOk() (*AWSLogsConfig, bool)`

GetLogsConfigOk returns a tuple with the LogsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogsConfig

`func (o *AWSAccountResponseAttributes) SetLogsConfig(v AWSLogsConfig)`

SetLogsConfig sets LogsConfig field to given value.

### HasLogsConfig

`func (o *AWSAccountResponseAttributes) HasLogsConfig() bool`

HasLogsConfig returns a boolean if a field has been set.

### GetMetricsConfig

`func (o *AWSAccountResponseAttributes) GetMetricsConfig() AWSMetricsConfig`

GetMetricsConfig returns the MetricsConfig field if non-nil, zero value otherwise.

### GetMetricsConfigOk

`func (o *AWSAccountResponseAttributes) GetMetricsConfigOk() (*AWSMetricsConfig, bool)`

GetMetricsConfigOk returns a tuple with the MetricsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricsConfig

`func (o *AWSAccountResponseAttributes) SetMetricsConfig(v AWSMetricsConfig)`

SetMetricsConfig sets MetricsConfig field to given value.

### HasMetricsConfig

`func (o *AWSAccountResponseAttributes) HasMetricsConfig() bool`

HasMetricsConfig returns a boolean if a field has been set.

### GetModifiedAt

`func (o *AWSAccountResponseAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *AWSAccountResponseAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *AWSAccountResponseAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *AWSAccountResponseAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetResourcesConfig

`func (o *AWSAccountResponseAttributes) GetResourcesConfig() AWSResourcesConfig`

GetResourcesConfig returns the ResourcesConfig field if non-nil, zero value otherwise.

### GetResourcesConfigOk

`func (o *AWSAccountResponseAttributes) GetResourcesConfigOk() (*AWSResourcesConfig, bool)`

GetResourcesConfigOk returns a tuple with the ResourcesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourcesConfig

`func (o *AWSAccountResponseAttributes) SetResourcesConfig(v AWSResourcesConfig)`

SetResourcesConfig sets ResourcesConfig field to given value.

### HasResourcesConfig

`func (o *AWSAccountResponseAttributes) HasResourcesConfig() bool`

HasResourcesConfig returns a boolean if a field has been set.

### GetTracesConfig

`func (o *AWSAccountResponseAttributes) GetTracesConfig() AWSTracesConfig`

GetTracesConfig returns the TracesConfig field if non-nil, zero value otherwise.

### GetTracesConfigOk

`func (o *AWSAccountResponseAttributes) GetTracesConfigOk() (*AWSTracesConfig, bool)`

GetTracesConfigOk returns a tuple with the TracesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTracesConfig

`func (o *AWSAccountResponseAttributes) SetTracesConfig(v AWSTracesConfig)`

SetTracesConfig sets TracesConfig field to given value.

### HasTracesConfig

`func (o *AWSAccountResponseAttributes) HasTracesConfig() bool`

HasTracesConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


