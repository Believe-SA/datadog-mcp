# ConfluentAccountResourceAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnableCustomMetrics** | Pointer to **bool** | Enable the &#x60;custom.consumer_lag_offset&#x60; metric, which contains extra metric tags. | [optional] [default to false]
**Id** | Pointer to **string** | The ID associated with a Confluent resource. | [optional] 
**ResourceType** | **string** | The resource type of the Resource. Can be &#x60;kafka&#x60;, &#x60;connector&#x60;, &#x60;ksql&#x60;, or &#x60;schema_registry&#x60;. | 
**Tags** | Pointer to **[]string** | A list of strings representing tags. Can be a single key, or key-value pairs separated by a colon. | [optional] 

## Methods

### NewConfluentAccountResourceAttributes

`func NewConfluentAccountResourceAttributes(resourceType string, ) *ConfluentAccountResourceAttributes`

NewConfluentAccountResourceAttributes instantiates a new ConfluentAccountResourceAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountResourceAttributesWithDefaults

`func NewConfluentAccountResourceAttributesWithDefaults() *ConfluentAccountResourceAttributes`

NewConfluentAccountResourceAttributesWithDefaults instantiates a new ConfluentAccountResourceAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnableCustomMetrics

`func (o *ConfluentAccountResourceAttributes) GetEnableCustomMetrics() bool`

GetEnableCustomMetrics returns the EnableCustomMetrics field if non-nil, zero value otherwise.

### GetEnableCustomMetricsOk

`func (o *ConfluentAccountResourceAttributes) GetEnableCustomMetricsOk() (*bool, bool)`

GetEnableCustomMetricsOk returns a tuple with the EnableCustomMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableCustomMetrics

`func (o *ConfluentAccountResourceAttributes) SetEnableCustomMetrics(v bool)`

SetEnableCustomMetrics sets EnableCustomMetrics field to given value.

### HasEnableCustomMetrics

`func (o *ConfluentAccountResourceAttributes) HasEnableCustomMetrics() bool`

HasEnableCustomMetrics returns a boolean if a field has been set.

### GetId

`func (o *ConfluentAccountResourceAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConfluentAccountResourceAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConfluentAccountResourceAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ConfluentAccountResourceAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetResourceType

`func (o *ConfluentAccountResourceAttributes) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ConfluentAccountResourceAttributes) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ConfluentAccountResourceAttributes) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.


### GetTags

`func (o *ConfluentAccountResourceAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ConfluentAccountResourceAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ConfluentAccountResourceAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ConfluentAccountResourceAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


