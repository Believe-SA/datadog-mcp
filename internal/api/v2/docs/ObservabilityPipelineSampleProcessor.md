# ObservabilityPipelineSampleProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Percentage** | Pointer to **float64** | The percentage of logs to sample. | [optional] 
**Rate** | Pointer to **int64** | Number of events to sample (1 in N). | [optional] 
**Type** | [**ObservabilityPipelineSampleProcessorType**](ObservabilityPipelineSampleProcessorType.md) |  | [default to SAMPLE]

## Methods

### NewObservabilityPipelineSampleProcessor

`func NewObservabilityPipelineSampleProcessor(id string, include string, inputs []string, type_ ObservabilityPipelineSampleProcessorType, ) *ObservabilityPipelineSampleProcessor`

NewObservabilityPipelineSampleProcessor instantiates a new ObservabilityPipelineSampleProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSampleProcessorWithDefaults

`func NewObservabilityPipelineSampleProcessorWithDefaults() *ObservabilityPipelineSampleProcessor`

NewObservabilityPipelineSampleProcessorWithDefaults instantiates a new ObservabilityPipelineSampleProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSampleProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSampleProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSampleProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineSampleProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineSampleProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineSampleProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineSampleProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSampleProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSampleProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetPercentage

`func (o *ObservabilityPipelineSampleProcessor) GetPercentage() float64`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *ObservabilityPipelineSampleProcessor) GetPercentageOk() (*float64, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *ObservabilityPipelineSampleProcessor) SetPercentage(v float64)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *ObservabilityPipelineSampleProcessor) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetRate

`func (o *ObservabilityPipelineSampleProcessor) GetRate() int64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *ObservabilityPipelineSampleProcessor) GetRateOk() (*int64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *ObservabilityPipelineSampleProcessor) SetRate(v int64)`

SetRate sets Rate field to given value.

### HasRate

`func (o *ObservabilityPipelineSampleProcessor) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSampleProcessor) GetType() ObservabilityPipelineSampleProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSampleProcessor) GetTypeOk() (*ObservabilityPipelineSampleProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSampleProcessor) SetType(v ObservabilityPipelineSampleProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


