# ConfluentResourceRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnableCustomMetrics** | Pointer to **bool** | Enable the &#x60;custom.consumer_lag_offset&#x60; metric, which contains extra metric tags. | [optional] [default to false]
**ResourceType** | **string** | The resource type of the Resource. Can be &#x60;kafka&#x60;, &#x60;connector&#x60;, &#x60;ksql&#x60;, or &#x60;schema_registry&#x60;. | 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentResourceRequestAttributes

`func NewConfluentResourceRequestAttributes(resourceType string, ) *ConfluentResourceRequestAttributes`

NewConfluentResourceRequestAttributes instantiates a new ConfluentResourceRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentResourceRequestAttributesWithDefaults

`func NewConfluentResourceRequestAttributesWithDefaults() *ConfluentResourceRequestAttributes`

NewConfluentResourceRequestAttributesWithDefaults instantiates a new ConfluentResourceRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnableCustomMetrics

`func (o *ConfluentResourceRequestAttributes) GetEnableCustomMetrics() bool`

GetEnableCustomMetrics returns the EnableCustomMetrics field if non-nil, zero value otherwise.

### GetEnableCustomMetricsOk

`func (o *ConfluentResourceRequestAttributes) GetEnableCustomMetricsOk() (*bool, bool)`

GetEnableCustomMetricsOk returns a tuple with the EnableCustomMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCustomMetrics

`func (o *ConfluentResourceRequestAttributes) SetEnableCustomMetrics(v bool)`

SetEnableCustomMetrics sets EnableCustomMetrics field to given value.

### HasEnableCustomMetrics

`func (o *ConfluentResourceRequestAttributes) HasEnableCustomMetrics() bool`

HasEnableCustomMetrics returns a boolean if a field has been set.

### GetResourceType

`func (o *ConfluentResourceRequestAttributes) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ConfluentResourceRequestAttributes) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ConfluentResourceRequestAttributes) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.


### GetTags

`func (o *ConfluentResourceRequestAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentResourceRequestAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentResourceRequestAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentResourceRequestAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


