# ObservabilityPipelineParseGrokProcessorRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MatchRules** | [**[]ObservabilityPipelineParseGrokProcessorRuleMatchRule**](ObservabilityPipelineParseGrokProcessorRuleMatchRule.md) | A list of Grok parsing rules that define how to extract fields from the source field. Each rule must contain a name and a valid Grok pattern.  | 
**Source** | **string** | The name of the field in the log event to apply the Grok rules to. | 
**SupportRules** | Pointer to [**[]ObservabilityPipelineParseGrokProcessorRuleSupportRule**](ObservabilityPipelineParseGrokProcessorRuleSupportRule.md) | A list of Grok helper rules that can be referenced by the parsing rules.  | [optional] 

## Methods

### NewObservabilityPipelineParseGrokProcessorRule

`func NewObservabilityPipelineParseGrokProcessorRule(matchRules []ObservabilityPipelineParseGrokProcessorRuleMatchRule, source string, ) *ObservabilityPipelineParseGrokProcessorRule`

NewObservabilityPipelineParseGrokProcessorRule instantiates a new ObservabilityPipelineParseGrokProcessorRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineParseGrokProcessorRuleWithDefaults

`func NewObservabilityPipelineParseGrokProcessorRuleWithDefaults() *ObservabilityPipelineParseGrokProcessorRule`

NewObservabilityPipelineParseGrokProcessorRuleWithDefaults instantiates a new ObservabilityPipelineParseGrokProcessorRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMatchRules

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetMatchRules() []ObservabilityPipelineParseGrokProcessorRuleMatchRule`

GetMatchRules returns the MatchRules field if non-nil, zero value otherwise.

### GetMatchRulesOk

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetMatchRulesOk() (*[]ObservabilityPipelineParseGrokProcessorRuleMatchRule, bool)`

GetMatchRulesOk returns a tuple with the MatchRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchRules

`func (o *ObservabilityPipelineParseGrokProcessorRule) SetMatchRules(v []ObservabilityPipelineParseGrokProcessorRuleMatchRule)`

SetMatchRules sets MatchRules field to given value.


### GetSource

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ObservabilityPipelineParseGrokProcessorRule) SetSource(v string)`

SetSource sets Source field to given value.


### GetSupportRules

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetSupportRules() []ObservabilityPipelineParseGrokProcessorRuleSupportRule`

GetSupportRules returns the SupportRules field if non-nil, zero value otherwise.

### GetSupportRulesOk

`func (o *ObservabilityPipelineParseGrokProcessorRule) GetSupportRulesOk() (*[]ObservabilityPipelineParseGrokProcessorRuleSupportRule, bool)`

GetSupportRulesOk returns a tuple with the SupportRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRules

`func (o *ObservabilityPipelineParseGrokProcessorRule) SetSupportRules(v []ObservabilityPipelineParseGrokProcessorRuleSupportRule)`

SetSupportRules sets SupportRules field to given value.

### HasSupportRules

`func (o *ObservabilityPipelineParseGrokProcessorRule) HasSupportRules() bool`

HasSupportRules returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


