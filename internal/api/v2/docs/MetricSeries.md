# MetricSeries

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to **int64** | If the type of the metric is rate or count, define the corresponding interval in seconds. | [optional] 
**Metadata** | Pointer to [**MetricMetadata**](MetricMetadata.md) |  | [optional] 
**Metric** | **string** | The name of the timeseries. | 
**Points** | [**[]MetricPoint**](MetricPoint.md) | Points relating to a metric. All points must be objects with timestamp and a scalar value (cannot be a string). Timestamps should be in POSIX time in seconds, and cannot be more than ten minutes in the future or more than one hour in the past. | 
**Resources** | Pointer to [**[]MetricResource**](MetricResource.md) | A list of resources to associate with this metric. | [optional] 
**SourceTypeName** | Pointer to **string** | The source type name. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags associated with the metric. | [optional] 
**Type** | Pointer to [**MetricIntakeType**](MetricIntakeType.md) |  | [optional] 
**Unit** | Pointer to **string** | The unit of point value. | [optional] 

## Methods

### NewMetricSeries

`func NewMetricSeries(metric string, points []MetricPoint, ) *MetricSeries`

NewMetricSeries instantiates a new MetricSeries object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricSeriesWithDefaults

`func NewMetricSeriesWithDefaults() *MetricSeries`

NewMetricSeriesWithDefaults instantiates a new MetricSeries object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *MetricSeries) GetInterval() int64`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *MetricSeries) GetIntervalOk() (*int64, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *MetricSeries) SetInterval(v int64)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *MetricSeries) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetMetadata

`func (o *MetricSeries) GetMetadata() MetricMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MetricSeries) GetMetadataOk() (*MetricMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MetricSeries) SetMetadata(v MetricMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MetricSeries) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetMetric

`func (o *MetricSeries) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *MetricSeries) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *MetricSeries) SetMetric(v string)`

SetMetric sets Metric field to given value.


### GetPoints

`func (o *MetricSeries) GetPoints() []MetricPoint`

GetPoints returns the Points field if non-nil, zero value otherwise.

### GetPointsOk

`func (o *MetricSeries) GetPointsOk() (*[]MetricPoint, bool)`

GetPointsOk returns a tuple with the Points field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoints

`func (o *MetricSeries) SetPoints(v []MetricPoint)`

SetPoints sets Points field to given value.


### GetResources

`func (o *MetricSeries) GetResources() []MetricResource`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *MetricSeries) GetResourcesOk() (*[]MetricResource, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *MetricSeries) SetResources(v []MetricResource)`

SetResources sets Resources field to given value.

### HasResources

`func (o *MetricSeries) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetSourceTypeName

`func (o *MetricSeries) GetSourceTypeName() string`

GetSourceTypeName returns the SourceTypeName field if non-nil, zero value otherwise.

### GetSourceTypeNameOk

`func (o *MetricSeries) GetSourceTypeNameOk() (*string, bool)`

GetSourceTypeNameOk returns a tuple with the SourceTypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTypeName

`func (o *MetricSeries) SetSourceTypeName(v string)`

SetSourceTypeName sets SourceTypeName field to given value.

### HasSourceTypeName

`func (o *MetricSeries) HasSourceTypeName() bool`

HasSourceTypeName returns a boolean if a field has been set.

### GetTags

`func (o *MetricSeries) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MetricSeries) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MetricSeries) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MetricSeries) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetType

`func (o *MetricSeries) GetType() MetricIntakeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricSeries) GetTypeOk() (*MetricIntakeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricSeries) SetType(v MetricIntakeType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricSeries) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUnit

`func (o *MetricSeries) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *MetricSeries) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *MetricSeries) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *MetricSeries) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


