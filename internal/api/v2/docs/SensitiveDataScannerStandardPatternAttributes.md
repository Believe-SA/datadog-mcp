# SensitiveDataScannerStandardPatternAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the standard pattern. | [optional] 
**IncludedKeywords** | Pointer to **[]string** | List of included keywords. | [optional] 
**Name** | Pointer to **string** | Name of the standard pattern. | [optional] 
**Pattern** | Pointer to **string** | (Deprecated) Regex to match, optionally documented for older standard rules. Refer to the &#x60;description&#x60; field to understand what the rule does. | [optional] 
**Priority** | Pointer to **int64** | Integer from 1 (high) to 5 (low) indicating standard pattern issue severity. | [optional] 
**Tags** | Pointer to **[]string** | List of tags. | [optional] 

## Methods

### NewSensitiveDataScannerStandardPatternAttributes

`func NewSensitiveDataScannerStandardPatternAttributes() *SensitiveDataScannerStandardPatternAttributes`

NewSensitiveDataScannerStandardPatternAttributes instantiates a new SensitiveDataScannerStandardPatternAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerStandardPatternAttributesWithDefaults

`func NewSensitiveDataScannerStandardPatternAttributesWithDefaults() *SensitiveDataScannerStandardPatternAttributes`

NewSensitiveDataScannerStandardPatternAttributesWithDefaults instantiates a new SensitiveDataScannerStandardPatternAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *SensitiveDataScannerStandardPatternAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SensitiveDataScannerStandardPatternAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SensitiveDataScannerStandardPatternAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIncludedKeywords

`func (o *SensitiveDataScannerStandardPatternAttributes) GetIncludedKeywords() []string`

GetIncludedKeywords returns the IncludedKeywords field if non-nil, zero value otherwise.

### GetIncludedKeywordsOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetIncludedKeywordsOk() (*[]string, bool)`

GetIncludedKeywordsOk returns a tuple with the IncludedKeywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedKeywords

`func (o *SensitiveDataScannerStandardPatternAttributes) SetIncludedKeywords(v []string)`

SetIncludedKeywords sets IncludedKeywords field to given value.

### HasIncludedKeywords

`func (o *SensitiveDataScannerStandardPatternAttributes) HasIncludedKeywords() bool`

HasIncludedKeywords returns a boolean if a field has been set.

### GetName

`func (o *SensitiveDataScannerStandardPatternAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SensitiveDataScannerStandardPatternAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SensitiveDataScannerStandardPatternAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPattern

`func (o *SensitiveDataScannerStandardPatternAttributes) GetPattern() string`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetPatternOk() (*string, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *SensitiveDataScannerStandardPatternAttributes) SetPattern(v string)`

SetPattern sets Pattern field to given value.

### HasPattern

`func (o *SensitiveDataScannerStandardPatternAttributes) HasPattern() bool`

HasPattern returns a boolean if a field has been set.

### GetPriority

`func (o *SensitiveDataScannerStandardPatternAttributes) GetPriority() int64`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetPriorityOk() (*int64, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *SensitiveDataScannerStandardPatternAttributes) SetPriority(v int64)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *SensitiveDataScannerStandardPatternAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetTags

`func (o *SensitiveDataScannerStandardPatternAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SensitiveDataScannerStandardPatternAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SensitiveDataScannerStandardPatternAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SensitiveDataScannerStandardPatternAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


