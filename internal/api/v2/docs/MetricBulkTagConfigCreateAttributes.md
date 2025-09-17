# MetricBulkTagConfigCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emails** | Pointer to **[]string** | A list of account emails to notify when the configuration is applied. | [optional] 
**ExcludeTagsMode** | Pointer to **bool** | When set to true, the configuration will exclude the configured tags and include any other submitted tags. When set to false, the configuration will include the configured tags and exclude any other submitted tags. Defaults to false. | [optional] 
**IncludeActivelyQueriedTagsWindow** | Pointer to **float64** | When provided, all tags that have been actively queried are configured (and, therefore, remain queryable) for each metric that matches the given prefix.  Minimum value is 1 second, and maximum value is 7,776,000 seconds (90 days). | [optional] 
**OverrideExistingConfigurations** | Pointer to **bool** | When set to true, the configuration overrides any existing configurations for the given metric with the new set of tags in this configuration request. If false, old configurations are kept and are merged with the set of tags in this configuration request. Defaults to true. | [optional] 
**Tags** | Pointer to **[]string** | A list of tag names to apply to the configuration. | [optional] 

## Methods

### NewMetricBulkTagConfigCreateAttributes

`func NewMetricBulkTagConfigCreateAttributes() *MetricBulkTagConfigCreateAttributes`

NewMetricBulkTagConfigCreateAttributes instantiates a new MetricBulkTagConfigCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricBulkTagConfigCreateAttributesWithDefaults

`func NewMetricBulkTagConfigCreateAttributesWithDefaults() *MetricBulkTagConfigCreateAttributes`

NewMetricBulkTagConfigCreateAttributesWithDefaults instantiates a new MetricBulkTagConfigCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmails

`func (o *MetricBulkTagConfigCreateAttributes) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *MetricBulkTagConfigCreateAttributes) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *MetricBulkTagConfigCreateAttributes) SetEmails(v []string)`

SetEmails sets Emails field to given value.

### HasEmails

`func (o *MetricBulkTagConfigCreateAttributes) HasEmails() bool`

HasEmails returns a boolean if a field has been set.

### GetExcludeTagsMode

`func (o *MetricBulkTagConfigCreateAttributes) GetExcludeTagsMode() bool`

GetExcludeTagsMode returns the ExcludeTagsMode field if non-nil, zero value otherwise.

### GetExcludeTagsModeOk

`func (o *MetricBulkTagConfigCreateAttributes) GetExcludeTagsModeOk() (*bool, bool)`

GetExcludeTagsModeOk returns a tuple with the ExcludeTagsMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludeTagsMode

`func (o *MetricBulkTagConfigCreateAttributes) SetExcludeTagsMode(v bool)`

SetExcludeTagsMode sets ExcludeTagsMode field to given value.

### HasExcludeTagsMode

`func (o *MetricBulkTagConfigCreateAttributes) HasExcludeTagsMode() bool`

HasExcludeTagsMode returns a boolean if a field has been set.

### GetIncludeActivelyQueriedTagsWindow

`func (o *MetricBulkTagConfigCreateAttributes) GetIncludeActivelyQueriedTagsWindow() float64`

GetIncludeActivelyQueriedTagsWindow returns the IncludeActivelyQueriedTagsWindow field if non-nil, zero value otherwise.

### GetIncludeActivelyQueriedTagsWindowOk

`func (o *MetricBulkTagConfigCreateAttributes) GetIncludeActivelyQueriedTagsWindowOk() (*float64, bool)`

GetIncludeActivelyQueriedTagsWindowOk returns a tuple with the IncludeActivelyQueriedTagsWindow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeActivelyQueriedTagsWindow

`func (o *MetricBulkTagConfigCreateAttributes) SetIncludeActivelyQueriedTagsWindow(v float64)`

SetIncludeActivelyQueriedTagsWindow sets IncludeActivelyQueriedTagsWindow field to given value.

### HasIncludeActivelyQueriedTagsWindow

`func (o *MetricBulkTagConfigCreateAttributes) HasIncludeActivelyQueriedTagsWindow() bool`

HasIncludeActivelyQueriedTagsWindow returns a boolean if a field has been set.

### GetOverrideExistingConfigurations

`func (o *MetricBulkTagConfigCreateAttributes) GetOverrideExistingConfigurations() bool`

GetOverrideExistingConfigurations returns the OverrideExistingConfigurations field if non-nil, zero value otherwise.

### GetOverrideExistingConfigurationsOk

`func (o *MetricBulkTagConfigCreateAttributes) GetOverrideExistingConfigurationsOk() (*bool, bool)`

GetOverrideExistingConfigurationsOk returns a tuple with the OverrideExistingConfigurations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideExistingConfigurations

`func (o *MetricBulkTagConfigCreateAttributes) SetOverrideExistingConfigurations(v bool)`

SetOverrideExistingConfigurations sets OverrideExistingConfigurations field to given value.

### HasOverrideExistingConfigurations

`func (o *MetricBulkTagConfigCreateAttributes) HasOverrideExistingConfigurations() bool`

HasOverrideExistingConfigurations returns a boolean if a field has been set.

### GetTags

`func (o *MetricBulkTagConfigCreateAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MetricBulkTagConfigCreateAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MetricBulkTagConfigCreateAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MetricBulkTagConfigCreateAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


