# MetricTagCardinalitiesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]MetricTagCardinality**](MetricTagCardinality.md) | A list of tag cardinalities associated with the given metric. | [optional] 
**Meta** | Pointer to [**MetricTagCardinalitiesMeta**](MetricTagCardinalitiesMeta.md) |  | [optional] 

## Methods

### NewMetricTagCardinalitiesResponse

`func NewMetricTagCardinalitiesResponse() *MetricTagCardinalitiesResponse`

NewMetricTagCardinalitiesResponse instantiates a new MetricTagCardinalitiesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricTagCardinalitiesResponseWithDefaults

`func NewMetricTagCardinalitiesResponseWithDefaults() *MetricTagCardinalitiesResponse`

NewMetricTagCardinalitiesResponseWithDefaults instantiates a new MetricTagCardinalitiesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MetricTagCardinalitiesResponse) GetData() []MetricTagCardinality`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MetricTagCardinalitiesResponse) GetDataOk() (*[]MetricTagCardinality, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MetricTagCardinalitiesResponse) SetData(v []MetricTagCardinality)`

SetData sets Data field to given value.

### HasData

`func (o *MetricTagCardinalitiesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *MetricTagCardinalitiesResponse) GetMeta() MetricTagCardinalitiesMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *MetricTagCardinalitiesResponse) GetMetaOk() (*MetricTagCardinalitiesMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *MetricTagCardinalitiesResponse) SetMeta(v MetricTagCardinalitiesMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *MetricTagCardinalitiesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


