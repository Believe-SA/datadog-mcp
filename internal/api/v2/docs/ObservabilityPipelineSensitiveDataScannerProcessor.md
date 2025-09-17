# ObservabilityPipelineSensitiveDataScannerProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Rules** | [**[]ObservabilityPipelineSensitiveDataScannerProcessorRule**](ObservabilityPipelineSensitiveDataScannerProcessorRule.md) | A list of rules for identifying and acting on sensitive data patterns. | 
**Type** | [**ObservabilityPipelineSensitiveDataScannerProcessorType**](ObservabilityPipelineSensitiveDataScannerProcessorType.md) |  | [default to SENSITIVE_DATA_SCANNER]

## Methods

### NewObservabilityPipelineSensitiveDataScannerProcessor

`func NewObservabilityPipelineSensitiveDataScannerProcessor(id string, include string, inputs []string, rules []ObservabilityPipelineSensitiveDataScannerProcessorRule, type_ ObservabilityPipelineSensitiveDataScannerProcessorType, ) *ObservabilityPipelineSensitiveDataScannerProcessor`

NewObservabilityPipelineSensitiveDataScannerProcessor instantiates a new ObservabilityPipelineSensitiveDataScannerProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSensitiveDataScannerProcessorWithDefaults

`func NewObservabilityPipelineSensitiveDataScannerProcessorWithDefaults() *ObservabilityPipelineSensitiveDataScannerProcessor`

NewObservabilityPipelineSensitiveDataScannerProcessorWithDefaults instantiates a new ObservabilityPipelineSensitiveDataScannerProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRules

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetRules() []ObservabilityPipelineSensitiveDataScannerProcessorRule`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetRulesOk() (*[]ObservabilityPipelineSensitiveDataScannerProcessorRule, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) SetRules(v []ObservabilityPipelineSensitiveDataScannerProcessorRule)`

SetRules sets Rules field to given value.


### GetType

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetType() ObservabilityPipelineSensitiveDataScannerProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) GetTypeOk() (*ObservabilityPipelineSensitiveDataScannerProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSensitiveDataScannerProcessor) SetType(v ObservabilityPipelineSensitiveDataScannerProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


