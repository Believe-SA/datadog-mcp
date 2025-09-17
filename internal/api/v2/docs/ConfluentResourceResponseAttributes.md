# ConfluentResourceResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnableCustomMetrics** | Pointer to **bool** | Enable the &#x60;custom.consumer_lag_offset&#x60; metric, which contains extra metric tags. | [optional] [default to false]
**Id** | Pointer to **string** | The ID associated with the Confluent resource. | [optional] 
**ResourceType** | **string** | The resource type of the Resource. Can be &#x60;kafka&#x60;, &#x60;connector&#x60;, &#x60;ksql&#x60;, or &#x60;schema_registry&#x60;. | 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentResourceResponseAttributes

`func NewConfluentResourceResponseAttributes(resourceType string, ) *ConfluentResourceResponseAttributes`

NewConfluentResourceResponseAttributes instantiates a new ConfluentResourceResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentResourceResponseAttributesWithDefaults

`func NewConfluentResourceResponseAttributesWithDefaults() *ConfluentResourceResponseAttributes`

NewConfluentResourceResponseAttributesWithDefaults instantiates a new ConfluentResourceResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnableCustomMetrics

`func (o *ConfluentResourceResponseAttributes) GetEnableCustomMetrics() bool`

GetEnableCustomMetrics returns the EnableCustomMetrics field if non-nil, zero value otherwise.

### GetEnableCustomMetricsOk

`func (o *ConfluentResourceResponseAttributes) GetEnableCustomMetricsOk() (*bool, bool)`

GetEnableCustomMetricsOk returns a tuple with the EnableCustomMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCustomMetrics

`func (o *ConfluentResourceResponseAttributes) SetEnableCustomMetrics(v bool)`

SetEnableCustomMetrics sets EnableCustomMetrics field to given value.

### HasEnableCustomMetrics

`func (o *ConfluentResourceResponseAttributes) HasEnableCustomMetrics() bool`

HasEnableCustomMetrics returns a boolean if a field has been set.

### GetId

`func (o *ConfluentResourceResponseAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConfluentResourceResponseAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConfluentResourceResponseAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ConfluentResourceResponseAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetResourceType

`func (o *ConfluentResourceResponseAttributes) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ConfluentResourceResponseAttributes) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ConfluentResourceResponseAttributes) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.


### GetTags

`func (o *ConfluentResourceResponseAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentResourceResponseAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentResourceResponseAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentResourceResponseAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


