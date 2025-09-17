# ObservabilityPipelineParseGrokProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisableLibraryRules** | Pointer to **bool** | If set to &#x60;true&#x60;, disables the default Grok rules provided by Datadog. | [optional] [default to false]
**Id** | **string** | A unique identifier for this processor. | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Rules** | [**[]ObservabilityPipelineParseGrokProcessorRule**](ObservabilityPipelineParseGrokProcessorRule.md) | The list of Grok parsing rules. If multiple matching rules are provided, they are evaluated in order. The first successful match is applied. | 
**Type** | [**ObservabilityPipelineParseGrokProcessorType**](ObservabilityPipelineParseGrokProcessorType.md) |  | [default to PARSE_GROK]

## Methods

### NewObservabilityPipelineParseGrokProcessor

`func NewObservabilityPipelineParseGrokProcessor(id string, include string, inputs []string, rules []ObservabilityPipelineParseGrokProcessorRule, type_ ObservabilityPipelineParseGrokProcessorType, ) *ObservabilityPipelineParseGrokProcessor`

NewObservabilityPipelineParseGrokProcessor instantiates a new ObservabilityPipelineParseGrokProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineParseGrokProcessorWithDefaults

`func NewObservabilityPipelineParseGrokProcessorWithDefaults() *ObservabilityPipelineParseGrokProcessor`

NewObservabilityPipelineParseGrokProcessorWithDefaults instantiates a new ObservabilityPipelineParseGrokProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisableLibraryRules

`func (o *ObservabilityPipelineParseGrokProcessor) GetDisableLibraryRules() bool`

GetDisableLibraryRules returns the DisableLibraryRules field if non-nil, zero value otherwise.

### GetDisableLibraryRulesOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetDisableLibraryRulesOk() (*bool, bool)`

GetDisableLibraryRulesOk returns a tuple with the DisableLibraryRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableLibraryRules

`func (o *ObservabilityPipelineParseGrokProcessor) SetDisableLibraryRules(v bool)`

SetDisableLibraryRules sets DisableLibraryRules field to given value.

### HasDisableLibraryRules

`func (o *ObservabilityPipelineParseGrokProcessor) HasDisableLibraryRules() bool`

HasDisableLibraryRules returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineParseGrokProcessor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineParseGrokProcessor) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineParseGrokProcessor) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineParseGrokProcessor) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineParseGrokProcessor) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineParseGrokProcessor) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRules

`func (o *ObservabilityPipelineParseGrokProcessor) GetRules() []ObservabilityPipelineParseGrokProcessorRule`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetRulesOk() (*[]ObservabilityPipelineParseGrokProcessorRule, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *ObservabilityPipelineParseGrokProcessor) SetRules(v []ObservabilityPipelineParseGrokProcessorRule)`

SetRules sets Rules field to given value.


### GetType

`func (o *ObservabilityPipelineParseGrokProcessor) GetType() ObservabilityPipelineParseGrokProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineParseGrokProcessor) GetTypeOk() (*ObservabilityPipelineParseGrokProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineParseGrokProcessor) SetType(v ObservabilityPipelineParseGrokProcessorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


