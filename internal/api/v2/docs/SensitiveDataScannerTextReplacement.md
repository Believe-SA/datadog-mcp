# SensitiveDataScannerTextReplacement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NumberOfChars** | Pointer to **int64** | Required if type &#x3D;&#x3D; &#39;partial_replacement_from_beginning&#39; or &#39;partial_replacement_from_end&#39;. It must be &gt; 0. | [optional] 
**ReplacementString** | Pointer to **string** | Required if type &#x3D;&#x3D; &#39;replacement_string&#39;. | [optional] 
**ShouldSaveMatch** | Pointer to **bool** | Only valid when type &#x3D;&#x3D; &#x60;replacement_string&#x60;. When enabled, matches can be unmasked in logs by users with ‘Data Scanner Unmask’ permission. As a security best practice, avoid masking for highly-sensitive, long-lived data. | [optional] 
**Type** | Pointer to [**SensitiveDataScannerTextReplacementType**](SensitiveDataScannerTextReplacementType.md) |  | [optional] [default to NONE]

## Methods

### NewSensitiveDataScannerTextReplacement

`func NewSensitiveDataScannerTextReplacement() *SensitiveDataScannerTextReplacement`

NewSensitiveDataScannerTextReplacement instantiates a new SensitiveDataScannerTextReplacement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerTextReplacementWithDefaults

`func NewSensitiveDataScannerTextReplacementWithDefaults() *SensitiveDataScannerTextReplacement`

NewSensitiveDataScannerTextReplacementWithDefaults instantiates a new SensitiveDataScannerTextReplacement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNumberOfChars

`func (o *SensitiveDataScannerTextReplacement) GetNumberOfChars() int64`

GetNumberOfChars returns the NumberOfChars field if non-nil, zero value otherwise.

### GetNumberOfCharsOk

`func (o *SensitiveDataScannerTextReplacement) GetNumberOfCharsOk() (*int64, bool)`

GetNumberOfCharsOk returns a tuple with the NumberOfChars field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfChars

`func (o *SensitiveDataScannerTextReplacement) SetNumberOfChars(v int64)`

SetNumberOfChars sets NumberOfChars field to given value.

### HasNumberOfChars

`func (o *SensitiveDataScannerTextReplacement) HasNumberOfChars() bool`

HasNumberOfChars returns a boolean if a field has been set.

### GetReplacementString

`func (o *SensitiveDataScannerTextReplacement) GetReplacementString() string`

GetReplacementString returns the ReplacementString field if non-nil, zero value otherwise.

### GetReplacementStringOk

`func (o *SensitiveDataScannerTextReplacement) GetReplacementStringOk() (*string, bool)`

GetReplacementStringOk returns a tuple with the ReplacementString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacementString

`func (o *SensitiveDataScannerTextReplacement) SetReplacementString(v string)`

SetReplacementString sets ReplacementString field to given value.

### HasReplacementString

`func (o *SensitiveDataScannerTextReplacement) HasReplacementString() bool`

HasReplacementString returns a boolean if a field has been set.

### GetShouldSaveMatch

`func (o *SensitiveDataScannerTextReplacement) GetShouldSaveMatch() bool`

GetShouldSaveMatch returns the ShouldSaveMatch field if non-nil, zero value otherwise.

### GetShouldSaveMatchOk

`func (o *SensitiveDataScannerTextReplacement) GetShouldSaveMatchOk() (*bool, bool)`

GetShouldSaveMatchOk returns a tuple with the ShouldSaveMatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldSaveMatch

`func (o *SensitiveDataScannerTextReplacement) SetShouldSaveMatch(v bool)`

SetShouldSaveMatch sets ShouldSaveMatch field to given value.

### HasShouldSaveMatch

`func (o *SensitiveDataScannerTextReplacement) HasShouldSaveMatch() bool`

HasShouldSaveMatch returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerTextReplacement) GetType() SensitiveDataScannerTextReplacementType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerTextReplacement) GetTypeOk() (*SensitiveDataScannerTextReplacementType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerTextReplacement) SetType(v SensitiveDataScannerTextReplacementType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerTextReplacement) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


