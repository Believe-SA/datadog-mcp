# AWSAccountCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountTags** | Pointer to **[]string** | Tags to apply to all hosts and metrics reporting for this account. Defaults to &#x60;[]&#x60;. | [optional] 
**AuthConfig** | [**AWSAuthConfig**](AWSAuthConfig.md) |  | 
**AwsAccountId** | **string** | AWS Account ID. | 
**AwsPartition** | [**AWSAccountPartition**](AWSAccountPartition.md) |  | 
**AwsRegions** | Pointer to [**AWSRegions**](AWSRegions.md) |  | [optional] 
**LogsConfig** | Pointer to [**AWSLogsConfig**](AWSLogsConfig.md) |  | [optional] 
**MetricsConfig** | Pointer to [**AWSMetricsConfig**](AWSMetricsConfig.md) |  | [optional] 
**ResourcesConfig** | Pointer to [**AWSResourcesConfig**](AWSResourcesConfig.md) |  | [optional] 
**TracesConfig** | Pointer to [**AWSTracesConfig**](AWSTracesConfig.md) |  | [optional] 

## Methods

### NewAWSAccountCreateRequestAttributes

`func NewAWSAccountCreateRequestAttributes(authConfig AWSAuthConfig, awsAccountId string, awsPartition AWSAccountPartition, ) *AWSAccountCreateRequestAttributes`

NewAWSAccountCreateRequestAttributes instantiates a new AWSAccountCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountCreateRequestAttributesWithDefaults

`func NewAWSAccountCreateRequestAttributesWithDefaults() *AWSAccountCreateRequestAttributes`

NewAWSAccountCreateRequestAttributesWithDefaults instantiates a new AWSAccountCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountTags

`func (o *AWSAccountCreateRequestAttributes) GetAccountTags() []string`

GetAccountTags returns the AccountTags field if non-nil, zero value otherwise.

### GetAccountTagsOk

`func (o *AWSAccountCreateRequestAttributes) GetAccountTagsOk() (*[]string, bool)`

GetAccountTagsOk returns a tuple with the AccountTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountTags

`func (o *AWSAccountCreateRequestAttributes) SetAccountTags(v []string)`

SetAccountTags sets AccountTags field to given value.

### HasAccountTags

`func (o *AWSAccountCreateRequestAttributes) HasAccountTags() bool`

HasAccountTags returns a boolean if a field has been set.

### SetAccountTagsNil

`func (o *AWSAccountCreateRequestAttributes) SetAccountTagsNil(b bool)`

 SetAccountTagsNil sets the value for AccountTags to be an explicit nil

### UnsetAccountTags
`func (o *AWSAccountCreateRequestAttributes) UnsetAccountTags()`

UnsetAccountTags ensures that no value is present for AccountTags, not even an explicit nil
### GetAuthConfig

`func (o *AWSAccountCreateRequestAttributes) GetAuthConfig() AWSAuthConfig`

GetAuthConfig returns the AuthConfig field if non-nil, zero value otherwise.

### GetAuthConfigOk

`func (o *AWSAccountCreateRequestAttributes) GetAuthConfigOk() (*AWSAuthConfig, bool)`

GetAuthConfigOk returns a tuple with the AuthConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthConfig

`func (o *AWSAccountCreateRequestAttributes) SetAuthConfig(v AWSAuthConfig)`

SetAuthConfig sets AuthConfig field to given value.


### GetAwsAccountId

`func (o *AWSAccountCreateRequestAttributes) GetAwsAccountId() string`

GetAwsAccountId returns the AwsAccountId field if non-nil, zero value otherwise.

### GetAwsAccountIdOk

`func (o *AWSAccountCreateRequestAttributes) GetAwsAccountIdOk() (*string, bool)`

GetAwsAccountIdOk returns a tuple with the AwsAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsAccountId

`func (o *AWSAccountCreateRequestAttributes) SetAwsAccountId(v string)`

SetAwsAccountId sets AwsAccountId field to given value.


### GetAwsPartition

`func (o *AWSAccountCreateRequestAttributes) GetAwsPartition() AWSAccountPartition`

GetAwsPartition returns the AwsPartition field if non-nil, zero value otherwise.

### GetAwsPartitionOk

`func (o *AWSAccountCreateRequestAttributes) GetAwsPartitionOk() (*AWSAccountPartition, bool)`

GetAwsPartitionOk returns a tuple with the AwsPartition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsPartition

`func (o *AWSAccountCreateRequestAttributes) SetAwsPartition(v AWSAccountPartition)`

SetAwsPartition sets AwsPartition field to given value.


### GetAwsRegions

`func (o *AWSAccountCreateRequestAttributes) GetAwsRegions() AWSRegions`

GetAwsRegions returns the AwsRegions field if non-nil, zero value otherwise.

### GetAwsRegionsOk

`func (o *AWSAccountCreateRequestAttributes) GetAwsRegionsOk() (*AWSRegions, bool)`

GetAwsRegionsOk returns a tuple with the AwsRegions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRegions

`func (o *AWSAccountCreateRequestAttributes) SetAwsRegions(v AWSRegions)`

SetAwsRegions sets AwsRegions field to given value.

### HasAwsRegions

`func (o *AWSAccountCreateRequestAttributes) HasAwsRegions() bool`

HasAwsRegions returns a boolean if a field has been set.

### GetLogsConfig

`func (o *AWSAccountCreateRequestAttributes) GetLogsConfig() AWSLogsConfig`

GetLogsConfig returns the LogsConfig field if non-nil, zero value otherwise.

### GetLogsConfigOk

`func (o *AWSAccountCreateRequestAttributes) GetLogsConfigOk() (*AWSLogsConfig, bool)`

GetLogsConfigOk returns a tuple with the LogsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogsConfig

`func (o *AWSAccountCreateRequestAttributes) SetLogsConfig(v AWSLogsConfig)`

SetLogsConfig sets LogsConfig field to given value.

### HasLogsConfig

`func (o *AWSAccountCreateRequestAttributes) HasLogsConfig() bool`

HasLogsConfig returns a boolean if a field has been set.

### GetMetricsConfig

`func (o *AWSAccountCreateRequestAttributes) GetMetricsConfig() AWSMetricsConfig`

GetMetricsConfig returns the MetricsConfig field if non-nil, zero value otherwise.

### GetMetricsConfigOk

`func (o *AWSAccountCreateRequestAttributes) GetMetricsConfigOk() (*AWSMetricsConfig, bool)`

GetMetricsConfigOk returns a tuple with the MetricsConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricsConfig

`func (o *AWSAccountCreateRequestAttributes) SetMetricsConfig(v AWSMetricsConfig)`

SetMetricsConfig sets MetricsConfig field to given value.

### HasMetricsConfig

`func (o *AWSAccountCreateRequestAttributes) HasMetricsConfig() bool`

HasMetricsConfig returns a boolean if a field has been set.

### GetResourcesConfig

`func (o *AWSAccountCreateRequestAttributes) GetResourcesConfig() AWSResourcesConfig`

GetResourcesConfig returns the ResourcesConfig field if non-nil, zero value otherwise.

### GetResourcesConfigOk

`func (o *AWSAccountCreateRequestAttributes) GetResourcesConfigOk() (*AWSResourcesConfig, bool)`

GetResourcesConfigOk returns a tuple with the ResourcesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourcesConfig

`func (o *AWSAccountCreateRequestAttributes) SetResourcesConfig(v AWSResourcesConfig)`

SetResourcesConfig sets ResourcesConfig field to given value.

### HasResourcesConfig

`func (o *AWSAccountCreateRequestAttributes) HasResourcesConfig() bool`

HasResourcesConfig returns a boolean if a field has been set.

### GetTracesConfig

`func (o *AWSAccountCreateRequestAttributes) GetTracesConfig() AWSTracesConfig`

GetTracesConfig returns the TracesConfig field if non-nil, zero value otherwise.

### GetTracesConfigOk

`func (o *AWSAccountCreateRequestAttributes) GetTracesConfigOk() (*AWSTracesConfig, bool)`

GetTracesConfigOk returns a tuple with the TracesConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTracesConfig

`func (o *AWSAccountCreateRequestAttributes) SetTracesConfig(v AWSTracesConfig)`

SetTracesConfig sets TracesConfig field to given value.

### HasTracesConfig

`func (o *AWSAccountCreateRequestAttributes) HasTracesConfig() bool`

HasTracesConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


