# SensitiveDataScannerRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the rule. | [optional] 
**Type** | Pointer to [**SensitiveDataScannerRuleType**](SensitiveDataScannerRuleType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_RULE]

## Methods

### NewSensitiveDataScannerRule

`func NewSensitiveDataScannerRule() *SensitiveDataScannerRule`

NewSensitiveDataScannerRule instantiates a new SensitiveDataScannerRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerRuleWithDefaults

`func NewSensitiveDataScannerRuleWithDefaults() *SensitiveDataScannerRule`

NewSensitiveDataScannerRuleWithDefaults instantiates a new SensitiveDataScannerRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SensitiveDataScannerRule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerRule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerRule) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerRule) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerRule) GetType() SensitiveDataScannerRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerRule) GetTypeOk() (*SensitiveDataScannerRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerRule) SetType(v SensitiveDataScannerRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerRule) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


