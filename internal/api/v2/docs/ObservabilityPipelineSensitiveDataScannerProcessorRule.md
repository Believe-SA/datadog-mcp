# ObservabilityPipelineSensitiveDataScannerProcessorRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KeywordOptions** | Pointer to [**ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions**](ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions.md) |  | [optional] 
**Name** | **string** | A name identifying the rule. | 
**OnMatch** | [**ObservabilityPipelineSensitiveDataScannerProcessorAction**](ObservabilityPipelineSensitiveDataScannerProcessorAction.md) |  | 
**Pattern** | [**ObservabilityPipelineSensitiveDataScannerProcessorPattern**](ObservabilityPipelineSensitiveDataScannerProcessorPattern.md) |  | 
**Scope** | [**ObservabilityPipelineSensitiveDataScannerProcessorScope**](ObservabilityPipelineSensitiveDataScannerProcessorScope.md) |  | 
**Tags** | **[]string** | Tags assigned to this rule for filtering and classification. | 

## Methods

### NewObservabilityPipelineSensitiveDataScannerProcessorRule

`func NewObservabilityPipelineSensitiveDataScannerProcessorRule(name string, onMatch ObservabilityPipelineSensitiveDataScannerProcessorAction, pattern ObservabilityPipelineSensitiveDataScannerProcessorPattern, scope ObservabilityPipelineSensitiveDataScannerProcessorScope, tags []string, ) *ObservabilityPipelineSensitiveDataScannerProcessorRule`

NewObservabilityPipelineSensitiveDataScannerProcessorRule instantiates a new ObservabilityPipelineSensitiveDataScannerProcessorRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSensitiveDataScannerProcessorRuleWithDefaults

`func NewObservabilityPipelineSensitiveDataScannerProcessorRuleWithDefaults() *ObservabilityPipelineSensitiveDataScannerProcessorRule`

NewObservabilityPipelineSensitiveDataScannerProcessorRuleWithDefaults instantiates a new ObservabilityPipelineSensitiveDataScannerProcessorRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeywordOptions

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetKeywordOptions() ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions`

GetKeywordOptions returns the KeywordOptions field if non-nil, zero value otherwise.

### GetKeywordOptionsOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetKeywordOptionsOk() (*ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions, bool)`

GetKeywordOptionsOk returns a tuple with the KeywordOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeywordOptions

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetKeywordOptions(v ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions)`

SetKeywordOptions sets KeywordOptions field to given value.

### HasKeywordOptions

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) HasKeywordOptions() bool`

HasKeywordOptions returns a boolean if a field has been set.

### GetName

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetName(v string)`

SetName sets Name field to given value.


### GetOnMatch

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetOnMatch() ObservabilityPipelineSensitiveDataScannerProcessorAction`

GetOnMatch returns the OnMatch field if non-nil, zero value otherwise.

### GetOnMatchOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetOnMatchOk() (*ObservabilityPipelineSensitiveDataScannerProcessorAction, bool)`

GetOnMatchOk returns a tuple with the OnMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnMatch

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetOnMatch(v ObservabilityPipelineSensitiveDataScannerProcessorAction)`

SetOnMatch sets OnMatch field to given value.


### GetPattern

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetPattern() ObservabilityPipelineSensitiveDataScannerProcessorPattern`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetPatternOk() (*ObservabilityPipelineSensitiveDataScannerProcessorPattern, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetPattern(v ObservabilityPipelineSensitiveDataScannerProcessorPattern)`

SetPattern sets Pattern field to given value.


### GetScope

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetScope() ObservabilityPipelineSensitiveDataScannerProcessorScope`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetScopeOk() (*ObservabilityPipelineSensitiveDataScannerProcessorScope, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetScope(v ObservabilityPipelineSensitiveDataScannerProcessorScope)`

SetScope sets Scope field to given value.


### GetTags

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorRule) SetTags(v []string)`

SetTags sets Tags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


