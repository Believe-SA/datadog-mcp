# SensitiveDataScannerRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the rule. | [optional] 
**ExcludedNamespaces** | Pointer to **[]string** | Attributes excluded from the scan. If namespaces is provided, it has to be a sub-path of the namespaces array. | [optional] 
**IncludedKeywordConfiguration** | Pointer to [**SensitiveDataScannerIncludedKeywordConfiguration**](SensitiveDataScannerIncludedKeywordConfiguration.md) |  | [optional] 
**IsEnabled** | Pointer to **bool** | Whether or not the rule is enabled. | [optional] 
**Name** | Pointer to **string** | Name of the rule. | [optional] 
**Namespaces** | Pointer to **[]string** | Attributes included in the scan. If namespaces is empty or missing, all attributes except excluded_namespaces are scanned. If both are missing the whole event is scanned. | [optional] 
**Pattern** | Pointer to **string** | Not included if there is a relationship to a standard pattern. | [optional] 
**Priority** | Pointer to **int64** | Integer from 1 (high) to 5 (low) indicating rule issue severity. | [optional] 
**Tags** | Pointer to **[]string** | List of tags. | [optional] 
**TextReplacement** | Pointer to [**SensitiveDataScannerTextReplacement**](SensitiveDataScannerTextReplacement.md) |  | [optional] 

## Methods

### NewSensitiveDataScannerRuleAttributes

`func NewSensitiveDataScannerRuleAttributes() *SensitiveDataScannerRuleAttributes`

NewSensitiveDataScannerRuleAttributes instantiates a new SensitiveDataScannerRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerRuleAttributesWithDefaults

`func NewSensitiveDataScannerRuleAttributesWithDefaults() *SensitiveDataScannerRuleAttributes`

NewSensitiveDataScannerRuleAttributesWithDefaults instantiates a new SensitiveDataScannerRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *SensitiveDataScannerRuleAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SensitiveDataScannerRuleAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SensitiveDataScannerRuleAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SensitiveDataScannerRuleAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExcludedNamespaces

`func (o *SensitiveDataScannerRuleAttributes) GetExcludedNamespaces() []string`

GetExcludedNamespaces returns the ExcludedNamespaces field if non-nil, zero value otherwise.

### GetExcludedNamespacesOk

`func (o *SensitiveDataScannerRuleAttributes) GetExcludedNamespacesOk() (*[]string, bool)`

GetExcludedNamespacesOk returns a tuple with the ExcludedNamespaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludedNamespaces

`func (o *SensitiveDataScannerRuleAttributes) SetExcludedNamespaces(v []string)`

SetExcludedNamespaces sets ExcludedNamespaces field to given value.

### HasExcludedNamespaces

`func (o *SensitiveDataScannerRuleAttributes) HasExcludedNamespaces() bool`

HasExcludedNamespaces returns a boolean if a field has been set.

### GetIncludedKeywordConfiguration

`func (o *SensitiveDataScannerRuleAttributes) GetIncludedKeywordConfiguration() SensitiveDataScannerIncludedKeywordConfiguration`

GetIncludedKeywordConfiguration returns the IncludedKeywordConfiguration field if non-nil, zero value otherwise.

### GetIncludedKeywordConfigurationOk

`func (o *SensitiveDataScannerRuleAttributes) GetIncludedKeywordConfigurationOk() (*SensitiveDataScannerIncludedKeywordConfiguration, bool)`

GetIncludedKeywordConfigurationOk returns a tuple with the IncludedKeywordConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedKeywordConfiguration

`func (o *SensitiveDataScannerRuleAttributes) SetIncludedKeywordConfiguration(v SensitiveDataScannerIncludedKeywordConfiguration)`

SetIncludedKeywordConfiguration sets IncludedKeywordConfiguration field to given value.

### HasIncludedKeywordConfiguration

`func (o *SensitiveDataScannerRuleAttributes) HasIncludedKeywordConfiguration() bool`

HasIncludedKeywordConfiguration returns a boolean if a field has been set.

### GetIsEnabled

`func (o *SensitiveDataScannerRuleAttributes) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *SensitiveDataScannerRuleAttributes) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *SensitiveDataScannerRuleAttributes) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *SensitiveDataScannerRuleAttributes) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.

### GetName

`func (o *SensitiveDataScannerRuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SensitiveDataScannerRuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SensitiveDataScannerRuleAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SensitiveDataScannerRuleAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNamespaces

`func (o *SensitiveDataScannerRuleAttributes) GetNamespaces() []string`

GetNamespaces returns the Namespaces field if non-nil, zero value otherwise.

### GetNamespacesOk

`func (o *SensitiveDataScannerRuleAttributes) GetNamespacesOk() (*[]string, bool)`

GetNamespacesOk returns a tuple with the Namespaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespaces

`func (o *SensitiveDataScannerRuleAttributes) SetNamespaces(v []string)`

SetNamespaces sets Namespaces field to given value.

### HasNamespaces

`func (o *SensitiveDataScannerRuleAttributes) HasNamespaces() bool`

HasNamespaces returns a boolean if a field has been set.

### GetPattern

`func (o *SensitiveDataScannerRuleAttributes) GetPattern() string`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *SensitiveDataScannerRuleAttributes) GetPatternOk() (*string, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *SensitiveDataScannerRuleAttributes) SetPattern(v string)`

SetPattern sets Pattern field to given value.

### HasPattern

`func (o *SensitiveDataScannerRuleAttributes) HasPattern() bool`

HasPattern returns a boolean if a field has been set.

### GetPriority

`func (o *SensitiveDataScannerRuleAttributes) GetPriority() int64`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *SensitiveDataScannerRuleAttributes) GetPriorityOk() (*int64, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *SensitiveDataScannerRuleAttributes) SetPriority(v int64)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *SensitiveDataScannerRuleAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetTags

`func (o *SensitiveDataScannerRuleAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SensitiveDataScannerRuleAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SensitiveDataScannerRuleAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SensitiveDataScannerRuleAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTextReplacement

`func (o *SensitiveDataScannerRuleAttributes) GetTextReplacement() SensitiveDataScannerTextReplacement`

GetTextReplacement returns the TextReplacement field if non-nil, zero value otherwise.

### GetTextReplacementOk

`func (o *SensitiveDataScannerRuleAttributes) GetTextReplacementOk() (*SensitiveDataScannerTextReplacement, bool)`

GetTextReplacementOk returns a tuple with the TextReplacement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextReplacement

`func (o *SensitiveDataScannerRuleAttributes) SetTextReplacement(v SensitiveDataScannerTextReplacement)`

SetTextReplacement sets TextReplacement field to given value.

### HasTextReplacement

`func (o *SensitiveDataScannerRuleAttributes) HasTextReplacement() bool`

HasTextReplacement returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


