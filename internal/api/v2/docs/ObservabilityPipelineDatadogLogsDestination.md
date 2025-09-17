# ObservabilityPipelineDatadogLogsDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineDatadogLogsDestinationType**](ObservabilityPipelineDatadogLogsDestinationType.md) |  | [default to DATADOG_LOGS]

## Methods

### NewObservabilityPipelineDatadogLogsDestination

`func NewObservabilityPipelineDatadogLogsDestination(id string, inputs []string, type_ ObservabilityPipelineDatadogLogsDestinationType, ) *ObservabilityPipelineDatadogLogsDestination`

NewObservabilityPipelineDatadogLogsDestination instantiates a new ObservabilityPipelineDatadogLogsDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineDatadogLogsDestinationWithDefaults

`func NewObservabilityPipelineDatadogLogsDestinationWithDefaults() *ObservabilityPipelineDatadogLogsDestination`

NewObservabilityPipelineDatadogLogsDestinationWithDefaults instantiates a new ObservabilityPipelineDatadogLogsDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineDatadogLogsDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineDatadogLogsDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineDatadogLogsDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineDatadogLogsDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineDatadogLogsDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineDatadogLogsDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineDatadogLogsDestination) GetType() ObservabilityPipelineDatadogLogsDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineDatadogLogsDestination) GetTypeOk() (*ObservabilityPipelineDatadogLogsDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineDatadogLogsDestination) SetType(v ObservabilityPipelineDatadogLogsDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


