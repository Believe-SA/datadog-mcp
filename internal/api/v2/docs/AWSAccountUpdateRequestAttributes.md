# AWSAccountUpdateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountTags** | Pointer to **[]string** | Tags to apply to all hosts and metrics reporting for this account. Defaults to &#x60;[]&#x60;. | [optional] 
**AuthConfig** | Pointer to [**AWSAuthConfig**](AWSAuthConfig.md) |  | [optional] 
**AwsAccountId** | **string** | AWS Account ID. | 
**AwsPartition** | Pointer to [**AWSAccountPartition**](AWSAccountPartition.md) |  | [optional] 
**AwsRegions** | Pointer to [**AWSRegions**](AWSRegions.md) |  | [optional] 
**LogsConfig** | Pointer to [**AWSLogsConfig**](AWSLogsConfig.md) |  | [optional] 
**MetricsConfig** | Pointer to [**AWSMetricsConfig**](AWSMetricsConfig.md) |  | [optional] 
**ResourcesConfig** | Pointer to [**AWSResourcesConfig**](AWSResourcesConfig.md) |  | [optional] 
**TracesConfig** | Pointer to [**AWSTracesConfig**](AWSTracesConfig.md) |  | [optional] 

## Methods

### NewAWSAccountUpdateRequestAttributes

`func NewAWSAccountUpdateRequestAttributes(awsAccountId string, ) *AWSAccountUpdateRequestAttributes`

NewAWSAccountUpdateRequestAttributes instantiates a new AWSAccountUpdateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountUpdateRequestAttributesWithDefaults

`func NewAWSAccountUpdateRequestAttributesWithDefaults() *AWSAccountUpdateRequestAttributes`

NewAWSAccountUpdateRequestAttributesWithDefaults instantiates a new AWSAccountUpdateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountTags

`func (o *AWSAccountUpdateRequestAttributes) GetAccountTags() []string`

GetAccountTags returns the AccountTags field if non-nil, zero value otherwise.

### GetAccountTagsOk

`func (o *AWSAccountUpdateRequestAttributes) GetAccountTagsOk() (*[]string, bool)`

GetAccountTagsOk returns a tuple with the AccountTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountTags

`func (o *AWSAccountUpdateRequestAttributes) SetAccountTags(v []string)`

SetAccountTags sets AccountTags field to given value.

### HasAccountTags

`func (o *AWSAccountUpdateRequestAttributes) HasAccountTags() bool`

HasAccountTags returns a boolean if a field has been set.

### SetAccountTagsNil

`func (o *AWSAccountUpdateRequestAttributes) SetAccountTagsNil(b bool)`

 SetAccountTagsNil sets the value for AccountTags to be an explicit nil

### UnsetAccountTags
`func (o *AWSAccountUpdateRequestAttributes) UnsetAccountTags()`

UnsetAccountTags ensures that no value is present for AccountTags, not even an explicit nil
### GetAuthConfig

`func (o *AWSAccountUpdateRequestAttributes) GetAuthConfig() AWSAuthConfig`

GetAuthConfig returns the AuthConfig field if non-nil, zero value otherwise.

### GetAuthConfigOk

`func (o *AWSAccountUpdateRequestAttributes) GetAuthConfigOk() (*AWSAuthConfig, bool)`

GetAuthConfigOk returns a tuple with the AuthConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthConfig

`func (o *AWSAccountUpdateRequestAttributes) SetAuthConfig(v AWSAuthConfig)`

SetAuthConfig sets AuthConfig field to given value.

### HasAuthConfig

`func (o *AWSAccountUpdateRequestAttributes) HasAuthConfig() bool`

HasAuthConfig returns a boolean if a field has been set.

### GetAwsAccountId

`func (o *AWSAccountUpdateRequestAttributes) GetAwsAccountId() string`

GetAwsAccountId returns the AwsAccountId field if non-nil, zero value otherwise.

### GetAwsAccountIdOk

`func (o *AWSAccountUpdateRequestAttributes) GetAwsAccountIdOk() (*string, bool)`

GetAwsAccountIdOk returns a tuple with the AwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAccountId

`func (o *AWSAccountUpdateRequestAttributes) SetAwsAccountId(v string)`

SetAwsAccountId sets AwsAccountId field to given value.


### GetAwsPartition

`func (o *AWSAccountUpdateRequestAttributes) GetAwsPartition() AWSAccountPartition`

GetAwsPartition returns the AwsPartition field if non-nil, zero value otherwise.

### GetAwsPartitionOk

`func (o *AWSAccountUpdateRequestAttributes) GetAwsPartitionOk() (*AWSAccountPartition, bool)`

GetAwsPartitionOk returns a tuple with the AwsPartition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsPartition

`func (o *AWSAccountUpdateRequestAttributes) SetAwsPartition(v AWSAccountPartition)`

SetAwsPartition sets AwsPartition field to given value.

### HasAwsPartition

`func (o *AWSAccountUpdateRequestAttributes) HasAwsPartition() bool`

HasAwsPartition returns a boolean if a field has been set.

### GetAwsRegions

`func (o *AWSAccountUpdateRequestAttributes) GetAwsRegions() AWSRegions`

GetAwsRegions returns the AwsRegions field if non-nil, zero value otherwise.

### GetAwsRegionsOk

`func (o *AWSAccountUpdateRequestAttributes) GetAwsRegionsOk() (*AWSRegions, bool)`

GetAwsRegionsOk returns a tuple with the AwsRegions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRegions

`func (o *AWSAccountUpdateRequestAttributes) SetAwsRegions(v AWSRegions)`

SetAwsRegions sets AwsRegions field to given value.

### HasAwsRegions

`func (o *AWSAccountUpdateRequestAttributes) HasAwsRegions() bool`

HasAwsRegions returns a boolean if a field has been set.

### GetLogsConfig

`func (o *AWSAccountUpdateRequestAttributes) GetLogsConfig() AWSLogsConfig`

GetLogsConfig returns the LogsConfig field if non-nil, zero value otherwise.

### GetLogsConfigOk

`func (o *AWSAccountUpdateRequestAttributes) GetLogsConfigOk() (*AWSLogsConfig, bool)`

GetLogsConfigOk returns a tuple with the LogsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogsConfig

`func (o *AWSAccountUpdateRequestAttributes) SetLogsConfig(v AWSLogsConfig)`

SetLogsConfig sets LogsConfig field to given value.

### HasLogsConfig

`func (o *AWSAccountUpdateRequestAttributes) HasLogsConfig() bool`

HasLogsConfig returns a boolean if a field has been set.

### GetMetricsConfig

`func (o *AWSAccountUpdateRequestAttributes) GetMetricsConfig() AWSMetricsConfig`

GetMetricsConfig returns the MetricsConfig field if non-nil, zero value otherwise.

### GetMetricsConfigOk

`func (o *AWSAccountUpdateRequestAttributes) GetMetricsConfigOk() (*AWSMetricsConfig, bool)`

GetMetricsConfigOk returns a tuple with the MetricsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricsConfig

`func (o *AWSAccountUpdateRequestAttributes) SetMetricsConfig(v AWSMetricsConfig)`

SetMetricsConfig sets MetricsConfig field to given value.

### HasMetricsConfig

`func (o *AWSAccountUpdateRequestAttributes) HasMetricsConfig() bool`

HasMetricsConfig returns a boolean if a field has been set.

### GetResourcesConfig

`func (o *AWSAccountUpdateRequestAttributes) GetResourcesConfig() AWSResourcesConfig`

GetResourcesConfig returns the ResourcesConfig field if non-nil, zero value otherwise.

### GetResourcesConfigOk

`func (o *AWSAccountUpdateRequestAttributes) GetResourcesConfigOk() (*AWSResourcesConfig, bool)`

GetResourcesConfigOk returns a tuple with the ResourcesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourcesConfig

`func (o *AWSAccountUpdateRequestAttributes) SetResourcesConfig(v AWSResourcesConfig)`

SetResourcesConfig sets ResourcesConfig field to given value.

### HasResourcesConfig

`func (o *AWSAccountUpdateRequestAttributes) HasResourcesConfig() bool`

HasResourcesConfig returns a boolean if a field has been set.

### GetTracesConfig

`func (o *AWSAccountUpdateRequestAttributes) GetTracesConfig() AWSTracesConfig`

GetTracesConfig returns the TracesConfig field if non-nil, zero value otherwise.

### GetTracesConfigOk

`func (o *AWSAccountUpdateRequestAttributes) GetTracesConfigOk() (*AWSTracesConfig, bool)`

GetTracesConfigOk returns a tuple with the TracesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTracesConfig

`func (o *AWSAccountUpdateRequestAttributes) SetTracesConfig(v AWSTracesConfig)`

SetTracesConfig sets TracesConfig field to given value.

### HasTracesConfig

`func (o *AWSAccountUpdateRequestAttributes) HasTracesConfig() bool`

HasTracesConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


