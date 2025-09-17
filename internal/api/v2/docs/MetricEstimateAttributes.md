# MetricEstimateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EstimateType** | Pointer to [**MetricEstimateType**](MetricEstimateType.md) |  | [optional] [default to COUNT_OR_GAUGE]
**EstimatedAt** | Pointer to **time.Time** | Timestamp when the cardinality estimate was requested. | [optional] 
**EstimatedOutputSeries** | Pointer to **int64** | Estimated cardinality of the metric based on the queried configuration. | [optional] 

## Methods

### NewMetricEstimateAttributes

`func NewMetricEstimateAttributes() *MetricEstimateAttributes`

NewMetricEstimateAttributes instantiates a new MetricEstimateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricEstimateAttributesWithDefaults

`func NewMetricEstimateAttributesWithDefaults() *MetricEstimateAttributes`

NewMetricEstimateAttributesWithDefaults instantiates a new MetricEstimateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEstimateType

`func (o *MetricEstimateAttributes) GetEstimateType() MetricEstimateType`

GetEstimateType returns the EstimateType field if non-nil, zero value otherwise.

### GetEstimateTypeOk

`func (o *MetricEstimateAttributes) GetEstimateTypeOk() (*MetricEstimateType, bool)`

GetEstimateTypeOk returns a tuple with the EstimateType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimateType

`func (o *MetricEstimateAttributes) SetEstimateType(v MetricEstimateType)`

SetEstimateType sets EstimateType field to given value.

### HasEstimateType

`func (o *MetricEstimateAttributes) HasEstimateType() bool`

HasEstimateType returns a boolean if a field has been set.

### GetEstimatedAt

`func (o *MetricEstimateAttributes) GetEstimatedAt() time.Time`

GetEstimatedAt returns the EstimatedAt field if non-nil, zero value otherwise.

### GetEstimatedAtOk

`func (o *MetricEstimateAttributes) GetEstimatedAtOk() (*time.Time, bool)`

GetEstimatedAtOk returns a tuple with the EstimatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedAt

`func (o *MetricEstimateAttributes) SetEstimatedAt(v time.Time)`

SetEstimatedAt sets EstimatedAt field to given value.

### HasEstimatedAt

`func (o *MetricEstimateAttributes) HasEstimatedAt() bool`

HasEstimatedAt returns a boolean if a field has been set.

### GetEstimatedOutputSeries

`func (o *MetricEstimateAttributes) GetEstimatedOutputSeries() int64`

GetEstimatedOutputSeries returns the EstimatedOutputSeries field if non-nil, zero value otherwise.

### GetEstimatedOutputSeriesOk

`func (o *MetricEstimateAttributes) GetEstimatedOutputSeriesOk() (*int64, bool)`

GetEstimatedOutputSeriesOk returns a tuple with the EstimatedOutputSeries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedOutputSeries

`func (o *MetricEstimateAttributes) SetEstimatedOutputSeries(v int64)`

SetEstimatedOutputSeries sets EstimatedOutputSeries field to given value.

### HasEstimatedOutputSeries

`func (o *MetricEstimateAttributes) HasEstimatedOutputSeries() bool`

HasEstimatedOutputSeries returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


