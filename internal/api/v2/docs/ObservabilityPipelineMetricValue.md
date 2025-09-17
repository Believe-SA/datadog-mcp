# ObservabilityPipelineMetricValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Strategy** | [**ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy**](ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy.md) |  | 
**Field** | **string** | Name of the log field containing the numeric value to increment the metric by. | 

## Methods

### NewObservabilityPipelineMetricValue

`func NewObservabilityPipelineMetricValue(strategy ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy, field string, ) *ObservabilityPipelineMetricValue`

NewObservabilityPipelineMetricValue instantiates a new ObservabilityPipelineMetricValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineMetricValueWithDefaults

`func NewObservabilityPipelineMetricValueWithDefaults() *ObservabilityPipelineMetricValue`

NewObservabilityPipelineMetricValueWithDefaults instantiates a new ObservabilityPipelineMetricValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStrategy

`func (o *ObservabilityPipelineMetricValue) GetStrategy() ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy`

GetStrategy returns the Strategy field if non-nil, zero value otherwise.

### GetStrategyOk

`func (o *ObservabilityPipelineMetricValue) GetStrategyOk() (*ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy, bool)`

GetStrategyOk returns a tuple with the Strategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategy

`func (o *ObservabilityPipelineMetricValue) SetStrategy(v ObservabilityPipelineGeneratedMetricIncrementByFieldStrategy)`

SetStrategy sets Strategy field to given value.


### GetField

`func (o *ObservabilityPipelineMetricValue) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ObservabilityPipelineMetricValue) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ObservabilityPipelineMetricValue) SetField(v string)`

SetField sets Field field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


