# MetricsAndMetricTagConfigurationsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]MetricsAndMetricTagConfigurations**](MetricsAndMetricTagConfigurations.md) | Array of metrics and metric tag configurations. | [optional] 
**Links** | Pointer to [**MetricsListResponseLinks**](MetricsListResponseLinks.md) |  | [optional] 
**Meta** | Pointer to [**MetricPaginationMeta**](MetricPaginationMeta.md) |  | [optional] 

## Methods

### NewMetricsAndMetricTagConfigurationsResponse

`func NewMetricsAndMetricTagConfigurationsResponse() *MetricsAndMetricTagConfigurationsResponse`

NewMetricsAndMetricTagConfigurationsResponse instantiates a new MetricsAndMetricTagConfigurationsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricsAndMetricTagConfigurationsResponseWithDefaults

`func NewMetricsAndMetricTagConfigurationsResponseWithDefaults() *MetricsAndMetricTagConfigurationsResponse`

NewMetricsAndMetricTagConfigurationsResponseWithDefaults instantiates a new MetricsAndMetricTagConfigurationsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MetricsAndMetricTagConfigurationsResponse) GetData() []MetricsAndMetricTagConfigurations`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MetricsAndMetricTagConfigurationsResponse) GetDataOk() (*[]MetricsAndMetricTagConfigurations, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MetricsAndMetricTagConfigurationsResponse) SetData(v []MetricsAndMetricTagConfigurations)`

SetData sets Data field to given value.

### HasData

`func (o *MetricsAndMetricTagConfigurationsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *MetricsAndMetricTagConfigurationsResponse) GetLinks() MetricsListResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *MetricsAndMetricTagConfigurationsResponse) GetLinksOk() (*MetricsListResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *MetricsAndMetricTagConfigurationsResponse) SetLinks(v MetricsListResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *MetricsAndMetricTagConfigurationsResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetMeta

`func (o *MetricsAndMetricTagConfigurationsResponse) GetMeta() MetricPaginationMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *MetricsAndMetricTagConfigurationsResponse) GetMetaOk() (*MetricPaginationMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *MetricsAndMetricTagConfigurationsResponse) SetMeta(v MetricPaginationMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *MetricsAndMetricTagConfigurationsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


