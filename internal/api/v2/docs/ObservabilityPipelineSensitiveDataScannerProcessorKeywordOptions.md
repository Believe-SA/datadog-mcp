# ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Keywords** | **[]string** | A list of keywords to match near the sensitive pattern. | 
**Proximity** | **int64** | Maximum number of tokens between a keyword and a sensitive value match. | 

## Methods

### NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions

`func NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions(keywords []string, proximity int64, ) *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions`

NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions instantiates a new ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptionsWithDefaults

`func NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptionsWithDefaults() *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions`

NewObservabilityPipelineSensitiveDataScannerProcessorKeywordOptionsWithDefaults instantiates a new ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeywords

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) GetKeywords() []string`

GetKeywords returns the Keywords field if non-nil, zero value otherwise.

### GetKeywordsOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) GetKeywordsOk() (*[]string, bool)`

GetKeywordsOk returns a tuple with the Keywords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeywords

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) SetKeywords(v []string)`

SetKeywords sets Keywords field to given value.


### GetProximity

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) GetProximity() int64`

GetProximity returns the Proximity field if non-nil, zero value otherwise.

### GetProximityOk

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) GetProximityOk() (*int64, bool)`

GetProximityOk returns a tuple with the Proximity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProximity

`func (o *ObservabilityPipelineSensitiveDataScannerProcessorKeywordOptions) SetProximity(v int64)`

SetProximity sets Proximity field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


