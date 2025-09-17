# ObservabilityPipelineThrottleProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupBy** | Pointer to **[]string** | Optional list of fields used to group events before the threshold has been reached. | [optional] 
**Id** | **string** | The unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the input for this processor. | 
**Threshold** | **int64** | the number of events allowed in a given time window. Events sent after the threshold has been reached, are dropped. | 
**Type** | [**ObservabilityPipelineThrottleProcessorType**](ObservabilityPipelineThrottleProcessorType.md) |  | [default to THROTTLE]
**Window** | **float64** | The time window in seconds over which the threshold applies. | 

## Methods

### NewObservabilityPipelineThrottleProcessor

`func NewObservabilityPipelineThrottleProcessor(id string, include string, inputs []string, threshold int64, type_ ObservabilityPipelineThrottleProcessorType, window float64, ) *ObservabilityPipelineThrottleProcessor`

NewObservabilityPipelineThrottleProcessor instantiates a new ObservabilityPipelineThrottleProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineThrottleProcessorWithDefaults

`func NewObservabilityPipelineThrottleProcessorWithDefaults() *ObservabilityPipelineThrottleProcessor`

NewObservabilityPipelineThrottleProcessorWithDefaults instantiates a new ObservabilityPipelineThrottleProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupBy

`func (o *ObservabilityPipelineThrottleProcessor) GetGroupBy() []string`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ObservabilityPipelineThrottleProcessor) GetGroupByOk() (*[]string, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ObservabilityPipelineThrottleProcessor) SetGroupBy(v []string)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ObservabilityPipelineThrottleProcessor) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineThrottleProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineThrottleProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineThrottleProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineThrottleProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineThrottleProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineThrottleProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineThrottleProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineThrottleProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineThrottleProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetThreshold

`func (o *ObservabilityPipelineThrottleProcessor) GetThreshold() int64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *ObservabilityPipelineThrottleProcessor) GetThresholdOk() (*int64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *ObservabilityPipelineThrottleProcessor) SetThreshold(v int64)`

SetThreshold sets Threshold field to given value.


### GetType

`func (o *ObservabilityPipelineThrottleProcessor) GetType() ObservabilityPipelineThrottleProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineThrottleProcessor) GetTypeOk() (*ObservabilityPipelineThrottleProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineThrottleProcessor) SetType(v ObservabilityPipelineThrottleProcessorType)`

SetType sets Type field to given value.


### GetWindow

`func (o *ObservabilityPipelineThrottleProcessor) GetWindow() float64`

GetWindow returns the Window field if non-nil, zero value otherwise.

### GetWindowOk

`func (o *ObservabilityPipelineThrottleProcessor) GetWindowOk() (*float64, bool)`

GetWindowOk returns a tuple with the Window field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindow

`func (o *ObservabilityPipelineThrottleProcessor) SetWindow(v float64)`

SetWindow sets Window field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


