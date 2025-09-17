# SensitiveDataScannerIncludedKeywordConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CharacterCount** | **int64** | The number of characters behind a match detected by Sensitive Data Scanner to look for the keywords defined. &#x60;character_count&#x60; should be greater than the maximum length of a keyword defined for a rule. | 
**Keywords** | **[]string** | Keyword list that will be checked during scanning in order to validate a match. The number of keywords in the list must be less than or equal to 30. | 
**UseRecommendedKeywords** | Pointer to **bool** | Should the rule use the underlying standard pattern keyword configuration. If set to &#x60;true&#x60;, the rule must be tied to a standard pattern. If set to &#x60;false&#x60;, the specified keywords and &#x60;character_count&#x60; are applied. | [optional] 

## Methods

### NewSensitiveDataScannerIncludedKeywordConfiguration

`func NewSensitiveDataScannerIncludedKeywordConfiguration(characterCount int64, keywords []string, ) *SensitiveDataScannerIncludedKeywordConfiguration`

NewSensitiveDataScannerIncludedKeywordConfiguration instantiates a new SensitiveDataScannerIncludedKeywordConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerIncludedKeywordConfigurationWithDefaults

`func NewSensitiveDataScannerIncludedKeywordConfigurationWithDefaults() *SensitiveDataScannerIncludedKeywordConfiguration`

NewSensitiveDataScannerIncludedKeywordConfigurationWithDefaults instantiates a new SensitiveDataScannerIncludedKeywordConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCharacterCount

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetCharacterCount() int64`

GetCharacterCount returns the CharacterCount field if non-nil, zero value otherwise.

### GetCharacterCountOk

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetCharacterCountOk() (*int64, bool)`

GetCharacterCountOk returns a tuple with the CharacterCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharacterCount

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) SetCharacterCount(v int64)`

SetCharacterCount sets CharacterCount field to given value.


### GetKeywords

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetKeywords() []string`

GetKeywords returns the Keywords field if non-nil, zero value otherwise.

### GetKeywordsOk

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetKeywordsOk() (*[]string, bool)`

GetKeywordsOk returns a tuple with the Keywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeywords

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) SetKeywords(v []string)`

SetKeywords sets Keywords field to given value.


### GetUseRecommendedKeywords

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetUseRecommendedKeywords() bool`

GetUseRecommendedKeywords returns the UseRecommendedKeywords field if non-nil, zero value otherwise.

### GetUseRecommendedKeywordsOk

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) GetUseRecommendedKeywordsOk() (*bool, bool)`

GetUseRecommendedKeywordsOk returns a tuple with the UseRecommendedKeywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseRecommendedKeywords

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) SetUseRecommendedKeywords(v bool)`

SetUseRecommendedKeywords sets UseRecommendedKeywords field to given value.

### HasUseRecommendedKeywords

`func (o *SensitiveDataScannerIncludedKeywordConfiguration) HasUseRecommendedKeywords() bool`

HasUseRecommendedKeywords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


