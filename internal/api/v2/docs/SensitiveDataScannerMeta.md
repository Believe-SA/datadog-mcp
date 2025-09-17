# SensitiveDataScannerMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CountLimit** | Pointer to **int64** | Maximum number of scanning rules allowed for the org. | [optional] 
**GroupCountLimit** | Pointer to **int64** | Maximum number of scanning groups allowed for the org. | [optional] 
**HasHighlightEnabled** | Pointer to **bool** | (Deprecated) Whether or not scanned events are highlighted in Logs or RUM for the org. | [optional] [default to true]
**HasMultiPassEnabled** | Pointer to **bool** | (Deprecated) Whether or not scanned events have multi-pass enabled. | [optional] 
**IsPciCompliant** | Pointer to **bool** | Whether or not the org is compliant to the payment card industry standard. | [optional] 
**Version** | Pointer to **int64** | Version of the API. | [optional] 

## Methods

### NewSensitiveDataScannerMeta

`func NewSensitiveDataScannerMeta() *SensitiveDataScannerMeta`

NewSensitiveDataScannerMeta instantiates a new SensitiveDataScannerMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerMetaWithDefaults

`func NewSensitiveDataScannerMetaWithDefaults() *SensitiveDataScannerMeta`

NewSensitiveDataScannerMetaWithDefaults instantiates a new SensitiveDataScannerMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCountLimit

`func (o *SensitiveDataScannerMeta) GetCountLimit() int64`

GetCountLimit returns the CountLimit field if non-nil, zero value otherwise.

### GetCountLimitOk

`func (o *SensitiveDataScannerMeta) GetCountLimitOk() (*int64, bool)`

GetCountLimitOk returns a tuple with the CountLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountLimit

`func (o *SensitiveDataScannerMeta) SetCountLimit(v int64)`

SetCountLimit sets CountLimit field to given value.

### HasCountLimit

`func (o *SensitiveDataScannerMeta) HasCountLimit() bool`

HasCountLimit returns a boolean if a field has been set.

### GetGroupCountLimit

`func (o *SensitiveDataScannerMeta) GetGroupCountLimit() int64`

GetGroupCountLimit returns the GroupCountLimit field if non-nil, zero value otherwise.

### GetGroupCountLimitOk

`func (o *SensitiveDataScannerMeta) GetGroupCountLimitOk() (*int64, bool)`

GetGroupCountLimitOk returns a tuple with the GroupCountLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupCountLimit

`func (o *SensitiveDataScannerMeta) SetGroupCountLimit(v int64)`

SetGroupCountLimit sets GroupCountLimit field to given value.

### HasGroupCountLimit

`func (o *SensitiveDataScannerMeta) HasGroupCountLimit() bool`

HasGroupCountLimit returns a boolean if a field has been set.

### GetHasHighlightEnabled

`func (o *SensitiveDataScannerMeta) GetHasHighlightEnabled() bool`

GetHasHighlightEnabled returns the HasHighlightEnabled field if non-nil, zero value otherwise.

### GetHasHighlightEnabledOk

`func (o *SensitiveDataScannerMeta) GetHasHighlightEnabledOk() (*bool, bool)`

GetHasHighlightEnabledOk returns a tuple with the HasHighlightEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasHighlightEnabled

`func (o *SensitiveDataScannerMeta) SetHasHighlightEnabled(v bool)`

SetHasHighlightEnabled sets HasHighlightEnabled field to given value.

### HasHasHighlightEnabled

`func (o *SensitiveDataScannerMeta) HasHasHighlightEnabled() bool`

HasHasHighlightEnabled returns a boolean if a field has been set.

### GetHasMultiPassEnabled

`func (o *SensitiveDataScannerMeta) GetHasMultiPassEnabled() bool`

GetHasMultiPassEnabled returns the HasMultiPassEnabled field if non-nil, zero value otherwise.

### GetHasMultiPassEnabledOk

`func (o *SensitiveDataScannerMeta) GetHasMultiPassEnabledOk() (*bool, bool)`

GetHasMultiPassEnabledOk returns a tuple with the HasMultiPassEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMultiPassEnabled

`func (o *SensitiveDataScannerMeta) SetHasMultiPassEnabled(v bool)`

SetHasMultiPassEnabled sets HasMultiPassEnabled field to given value.

### HasHasMultiPassEnabled

`func (o *SensitiveDataScannerMeta) HasHasMultiPassEnabled() bool`

HasHasMultiPassEnabled returns a boolean if a field has been set.

### GetIsPciCompliant

`func (o *SensitiveDataScannerMeta) GetIsPciCompliant() bool`

GetIsPciCompliant returns the IsPciCompliant field if non-nil, zero value otherwise.

### GetIsPciCompliantOk

`func (o *SensitiveDataScannerMeta) GetIsPciCompliantOk() (*bool, bool)`

GetIsPciCompliantOk returns a tuple with the IsPciCompliant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPciCompliant

`func (o *SensitiveDataScannerMeta) SetIsPciCompliant(v bool)`

SetIsPciCompliant sets IsPciCompliant field to given value.

### HasIsPciCompliant

`func (o *SensitiveDataScannerMeta) HasIsPciCompliant() bool`

HasIsPciCompliant returns a boolean if a field has been set.

### GetVersion

`func (o *SensitiveDataScannerMeta) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SensitiveDataScannerMeta) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SensitiveDataScannerMeta) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SensitiveDataScannerMeta) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


