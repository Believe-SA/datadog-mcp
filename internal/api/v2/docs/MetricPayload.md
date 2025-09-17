# MetricPayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Series** | [**[]MetricSeries**](MetricSeries.md) | A list of timeseries to submit to Datadog. | 

## Methods

### NewMetricPayload

`func NewMetricPayload(series []MetricSeries, ) *MetricPayload`

NewMetricPayload instantiates a new MetricPayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricPayloadWithDefaults

`func NewMetricPayloadWithDefaults() *MetricPayload`

NewMetricPayloadWithDefaults instantiates a new MetricPayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSeries

`func (o *MetricPayload) GetSeries() []MetricSeries`

GetSeries returns the Series field if non-nil, zero value otherwise.

### GetSeriesOk

`func (o *MetricPayload) GetSeriesOk() (*[]MetricSeries, bool)`

GetSeriesOk returns a tuple with the Series field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeries

`func (o *MetricPayload) SetSeries(v []MetricSeries)`

SetSeries sets Series field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


