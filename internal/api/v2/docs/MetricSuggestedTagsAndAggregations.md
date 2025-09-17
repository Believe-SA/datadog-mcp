# MetricSuggestedTagsAndAggregations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricSuggestedTagsAttributes**](MetricSuggestedTagsAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The metric name for this resource. | [optional] 
**Type** | Pointer to [**MetricActiveConfigurationType**](MetricActiveConfigurationType.md) |  | [optional] [default to ACTIVELY_QUERIED_CONFIGURATIONS]

## Methods

### NewMetricSuggestedTagsAndAggregations

`func NewMetricSuggestedTagsAndAggregations() *MetricSuggestedTagsAndAggregations`

NewMetricSuggestedTagsAndAggregations instantiates a new MetricSuggestedTagsAndAggregations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricSuggestedTagsAndAggregationsWithDefaults

`func NewMetricSuggestedTagsAndAggregationsWithDefaults() *MetricSuggestedTagsAndAggregations`

NewMetricSuggestedTagsAndAggregationsWithDefaults instantiates a new MetricSuggestedTagsAndAggregations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricSuggestedTagsAndAggregations) GetAttributes() MetricSuggestedTagsAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricSuggestedTagsAndAggregations) GetAttributesOk() (*MetricSuggestedTagsAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricSuggestedTagsAndAggregations) SetAttributes(v MetricSuggestedTagsAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricSuggestedTagsAndAggregations) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricSuggestedTagsAndAggregations) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricSuggestedTagsAndAggregations) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricSuggestedTagsAndAggregations) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MetricSuggestedTagsAndAggregations) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MetricSuggestedTagsAndAggregations) GetType() MetricActiveConfigurationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricSuggestedTagsAndAggregations) GetTypeOk() (*MetricActiveConfigurationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricSuggestedTagsAndAggregations) SetType(v MetricActiveConfigurationType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricSuggestedTagsAndAggregations) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


