# AWSMetricsConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutomuteEnabled** | Pointer to **bool** | Enable EC2 automute for AWS metrics. Defaults to &#x60;true&#x60;. | [optional] 
**CollectCloudwatchAlarms** | Pointer to **bool** | Enable CloudWatch alarms collection. Defaults to &#x60;false&#x60;. | [optional] 
**CollectCustomMetrics** | Pointer to **bool** | Enable custom metrics collection. Defaults to &#x60;false&#x60;. | [optional] 
**Enabled** | Pointer to **bool** | Enable AWS metrics collection. Defaults to &#x60;true&#x60;. | [optional] 
**NamespaceFilters** | Pointer to [**AWSNamespaceFilters**](AWSNamespaceFilters.md) |  | [optional] 
**TagFilters** | Pointer to [**[]AWSNamespaceTagFilter**](AWSNamespaceTagFilter.md) | AWS Metrics collection tag filters list. Defaults to &#x60;[]&#x60;. | [optional] 

## Methods

### NewAWSMetricsConfig

`func NewAWSMetricsConfig() *AWSMetricsConfig`

NewAWSMetricsConfig instantiates a new AWSMetricsConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSMetricsConfigWithDefaults

`func NewAWSMetricsConfigWithDefaults() *AWSMetricsConfig`

NewAWSMetricsConfigWithDefaults instantiates a new AWSMetricsConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutomuteEnabled

`func (o *AWSMetricsConfig) GetAutomuteEnabled() bool`

GetAutomuteEnabled returns the AutomuteEnabled field if non-nil, zero value otherwise.

### GetAutomuteEnabledOk

`func (o *AWSMetricsConfig) GetAutomuteEnabledOk() (*bool, bool)`

GetAutomuteEnabledOk returns a tuple with the AutomuteEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutomuteEnabled

`func (o *AWSMetricsConfig) SetAutomuteEnabled(v bool)`

SetAutomuteEnabled sets AutomuteEnabled field to given value.

### HasAutomuteEnabled

`func (o *AWSMetricsConfig) HasAutomuteEnabled() bool`

HasAutomuteEnabled returns a boolean if a field has been set.

### GetCollectCloudwatchAlarms

`func (o *AWSMetricsConfig) GetCollectCloudwatchAlarms() bool`

GetCollectCloudwatchAlarms returns the CollectCloudwatchAlarms field if non-nil, zero value otherwise.

### GetCollectCloudwatchAlarmsOk

`func (o *AWSMetricsConfig) GetCollectCloudwatchAlarmsOk() (*bool, bool)`

GetCollectCloudwatchAlarmsOk returns a tuple with the CollectCloudwatchAlarms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectCloudwatchAlarms

`func (o *AWSMetricsConfig) SetCollectCloudwatchAlarms(v bool)`

SetCollectCloudwatchAlarms sets CollectCloudwatchAlarms field to given value.

### HasCollectCloudwatchAlarms

`func (o *AWSMetricsConfig) HasCollectCloudwatchAlarms() bool`

HasCollectCloudwatchAlarms returns a boolean if a field has been set.

### GetCollectCustomMetrics

`func (o *AWSMetricsConfig) GetCollectCustomMetrics() bool`

GetCollectCustomMetrics returns the CollectCustomMetrics field if non-nil, zero value otherwise.

### GetCollectCustomMetricsOk

`func (o *AWSMetricsConfig) GetCollectCustomMetricsOk() (*bool, bool)`

GetCollectCustomMetricsOk returns a tuple with the CollectCustomMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectCustomMetrics

`func (o *AWSMetricsConfig) SetCollectCustomMetrics(v bool)`

SetCollectCustomMetrics sets CollectCustomMetrics field to given value.

### HasCollectCustomMetrics

`func (o *AWSMetricsConfig) HasCollectCustomMetrics() bool`

HasCollectCustomMetrics returns a boolean if a field has been set.

### GetEnabled

`func (o *AWSMetricsConfig) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *AWSMetricsConfig) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *AWSMetricsConfig) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *AWSMetricsConfig) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetNamespaceFilters

`func (o *AWSMetricsConfig) GetNamespaceFilters() AWSNamespaceFilters`

GetNamespaceFilters returns the NamespaceFilters field if non-nil, zero value otherwise.

### GetNamespaceFiltersOk

`func (o *AWSMetricsConfig) GetNamespaceFiltersOk() (*AWSNamespaceFilters, bool)`

GetNamespaceFiltersOk returns a tuple with the NamespaceFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespaceFilters

`func (o *AWSMetricsConfig) SetNamespaceFilters(v AWSNamespaceFilters)`

SetNamespaceFilters sets NamespaceFilters field to given value.

### HasNamespaceFilters

`func (o *AWSMetricsConfig) HasNamespaceFilters() bool`

HasNamespaceFilters returns a boolean if a field has been set.

### GetTagFilters

`func (o *AWSMetricsConfig) GetTagFilters() []AWSNamespaceTagFilter`

GetTagFilters returns the TagFilters field if non-nil, zero value otherwise.

### GetTagFiltersOk

`func (o *AWSMetricsConfig) GetTagFiltersOk() (*[]AWSNamespaceTagFilter, bool)`

GetTagFiltersOk returns a tuple with the TagFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagFilters

`func (o *AWSMetricsConfig) SetTagFilters(v []AWSNamespaceTagFilter)`

SetTagFilters sets TagFilters field to given value.

### HasTagFilters

`func (o *AWSMetricsConfig) HasTagFilters() bool`

HasTagFilters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


