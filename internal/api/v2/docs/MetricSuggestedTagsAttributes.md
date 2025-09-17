# MetricSuggestedTagsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActiveAggregations** | Pointer to [**[]MetricCustomAggregation**](MetricCustomAggregation.md) | List of aggregation combinations that have been actively queried. | [optional] 
**ActiveTags** | Pointer to **[]string** | List of tag keys that have been actively queried. | [optional] 

## Methods

### NewMetricSuggestedTagsAttributes

`func NewMetricSuggestedTagsAttributes() *MetricSuggestedTagsAttributes`

NewMetricSuggestedTagsAttributes instantiates a new MetricSuggestedTagsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricSuggestedTagsAttributesWithDefaults

`func NewMetricSuggestedTagsAttributesWithDefaults() *MetricSuggestedTagsAttributes`

NewMetricSuggestedTagsAttributesWithDefaults instantiates a new MetricSuggestedTagsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActiveAggregations

`func (o *MetricSuggestedTagsAttributes) GetActiveAggregations() []MetricCustomAggregation`

GetActiveAggregations returns the ActiveAggregations field if non-nil, zero value otherwise.

### GetActiveAggregationsOk

`func (o *MetricSuggestedTagsAttributes) GetActiveAggregationsOk() (*[]MetricCustomAggregation, bool)`

GetActiveAggregationsOk returns a tuple with the ActiveAggregations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveAggregations

`func (o *MetricSuggestedTagsAttributes) SetActiveAggregations(v []MetricCustomAggregation)`

SetActiveAggregations sets ActiveAggregations field to given value.

### HasActiveAggregations

`func (o *MetricSuggestedTagsAttributes) HasActiveAggregations() bool`

HasActiveAggregations returns a boolean if a field has been set.

### GetActiveTags

`func (o *MetricSuggestedTagsAttributes) GetActiveTags() []string`

GetActiveTags returns the ActiveTags field if non-nil, zero value otherwise.

### GetActiveTagsOk

`func (o *MetricSuggestedTagsAttributes) GetActiveTagsOk() (*[]string, bool)`

GetActiveTagsOk returns a tuple with the ActiveTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveTags

`func (o *MetricSuggestedTagsAttributes) SetActiveTags(v []string)`

SetActiveTags sets ActiveTags field to given value.

### HasActiveTags

`func (o *MetricSuggestedTagsAttributes) HasActiveTags() bool`

HasActiveTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


