# ObservabilityPipelineGeneratedMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupBy** | Pointer to **[]string** | Optional fields used to group the metric series. | [optional] 
**Include** | **string** | Datadog filter query to match logs for metric generation. | 
**MetricType** | [**ObservabilityPipelineGeneratedMetricMetricType**](ObservabilityPipelineGeneratedMetricMetricType.md) |  | 
**Name** | **string** | Name of the custom metric to be created. | 
**Value** | [**ObservabilityPipelineMetricValue**](ObservabilityPipelineMetricValue.md) |  | 

## Methods

### NewObservabilityPipelineGeneratedMetric

`func NewObservabilityPipelineGeneratedMetric(include string, metricType ObservabilityPipelineGeneratedMetricMetricType, name string, value ObservabilityPipelineMetricValue, ) *ObservabilityPipelineGeneratedMetric`

NewObservabilityPipelineGeneratedMetric instantiates a new ObservabilityPipelineGeneratedMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineGeneratedMetricWithDefaults

`func NewObservabilityPipelineGeneratedMetricWithDefaults() *ObservabilityPipelineGeneratedMetric`

NewObservabilityPipelineGeneratedMetricWithDefaults instantiates a new ObservabilityPipelineGeneratedMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupBy

`func (o *ObservabilityPipelineGeneratedMetric) GetGroupBy() []string`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ObservabilityPipelineGeneratedMetric) GetGroupByOk() (*[]string, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ObservabilityPipelineGeneratedMetric) SetGroupBy(v []string)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ObservabilityPipelineGeneratedMetric) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetInclude

`func (o *ObservabilityPipelineGeneratedMetric) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineGeneratedMetric) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineGeneratedMetric) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetMetricType

`func (o *ObservabilityPipelineGeneratedMetric) GetMetricType() ObservabilityPipelineGeneratedMetricMetricType`

GetMetricType returns the MetricType field if non-nil, zero value otherwise.

### GetMetricTypeOk

`func (o *ObservabilityPipelineGeneratedMetric) GetMetricTypeOk() (*ObservabilityPipelineGeneratedMetricMetricType, bool)`

GetMetricTypeOk returns a tuple with the MetricType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricType

`func (o *ObservabilityPipelineGeneratedMetric) SetMetricType(v ObservabilityPipelineGeneratedMetricMetricType)`

SetMetricType sets MetricType field to given value.


### GetName

`func (o *ObservabilityPipelineGeneratedMetric) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ObservabilityPipelineGeneratedMetric) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ObservabilityPipelineGeneratedMetric) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *ObservabilityPipelineGeneratedMetric) GetValue() ObservabilityPipelineMetricValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ObservabilityPipelineGeneratedMetric) GetValueOk() (*ObservabilityPipelineMetricValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ObservabilityPipelineGeneratedMetric) SetValue(v ObservabilityPipelineMetricValue)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


